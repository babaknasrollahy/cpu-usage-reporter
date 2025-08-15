package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"podUsageReporter/pkg/file"
	"podUsageReporter/pkg/model"
	"podUsageReporter/pkg/userInput"
	"sort"
	"text/template"
)



func main(){
	// Getting file name form user
	inputFileName, outputFileName, promAddress, err := userInput.ParseFlangs()
	if err != nil{
		panic(err)
	}
	// -------------------------
	var querys model.QueriesList
	querys = append(querys,
		 model.Queries{Label: "Avg" , Query: `sum(rate(container_cpu_usage_seconds_total{namespace="{{ .DeploymentNamespace }}", pod=~"{{ .DeploymentName }}-.*", image!="", container!=""}[24h])) by (pod, node)`} ,
		 model.Queries{Label: "Max" , Query: `sum by (pod, node)(max_over_time(sum by (pod, container)(rate(container_cpu_usage_seconds_total{namespace="{{ .DeploymentNamespace }}",pod=~"{{ .DeploymentName }}-.*",image!="",container!=""}[1m]))[24h:]))`} ,
		 model.Queries{Label: "Request" , Query: `sum(kube_pod_container_resource_requests{namespace="{{ .DeploymentNamespace }}", pod=~"{{ .DeploymentName }}-.*", resource="cpu"}) by (pod, node)`} ,
		 model.Queries{Label: "Limit" , Query: `sum(kube_pod_container_resource_limits{namespace="{{ .DeploymentNamespace }}", pod=~"{{ .DeploymentName }}-.*", resource="cpu"}) by (pod, node)`} ,
    )

	// Reading The content of pods file
	lines , err := file.ReadFile(inputFileName)
	if err != nil {
		fmt.Println("Error in reading file !! \n", err)
		return
	}
	// --------------------------------


	// Creating a List from all pods 
	var dataList model.InitDataList
	dataList.CreateInitData(&lines)
	// -----------------------------


	// Creating Respose List
	tempVal , err:= requestAndGetData(&dataList , &querys, promAddress)
	if err != nil {
		fmt.Println("Errro in requestAndGetData :\n" , err)
		return
	}
	var responseList model.PrometheusResponseList
	for	_, v := range tempVal.PodData {
		responseList = append(responseList, v)
		
	}

	// -----------------------


	// Sorting the response list base on node name 
	sort.Slice(responseList, func(i, j int) bool {
		return responseList[i].NodeName < responseList[j].NodeName
	})
	//--------------------------------------------


	// Creating PodsBase report
	err = file.CreatePodBaseCsvFile("pod_base_"+outputFileName, &responseList)
	if err != nil {
		fmt.Println("Error in creating pod base csv :\n", err)
		return
	}
	// ------------------------



	// Create NodeBase Report
	var nodeBaseObj model.NodeBaseReportList
	nodeBaseObj.CreateNodeBaseReport(responseList)
	file.CreateNodeBaseCsvFile("node_base_"+outputFileName , &nodeBaseObj)
	if err != nil {
		fmt.Println("Error in creating node base csv :\n", err)
		return
	}
	// ----------------------


	// Create DeploymentBase Report
	var depBaseObj model.DeploymentBaseReportList
	depBaseObj.CreateDeployemntBaseReport(responseList)
	file.CreateDepBaseCsvFile("deployment_base_"+ outputFileName, &depBaseObj)
	//-----------------------------


	fmt.Println("\nResult created successfully :)")
	return

}


func requestAndGetData(d *model.InitDataList , qu *model.QueriesList, promAddress string) (model.PodBaseReport , error){
	var responseMap model.PodBaseReport
	responseMap.PodData = map[string]model.PrometheusResponse{}
	tempStruct := struct {
		Status string `json:"status"`
		Data   struct {
				ResultType string `json:"resultType"`
				Result     []struct {
						Metric map[string]string `json:"metric"`
						Value  []interface{}     `json:"value"`
				} `json:"result"`
		} `json:"data"`
	}{}
	for _, podData := range *d {
		fmt.Print("\n*")
		for _, q := range *qu {
			temp , err := template.New("query").Parse(q.Query)
			if err != nil {
					fmt.Println("Error in parse query !!\n" , err)
					return model.PodBaseReport{},  err
			}
			// Creating URL
			var result bytes.Buffer
			temp.Execute(&result , podData)
			baseUrl := promAddress + "/api/v1/query"
			params := url.Values{}
			params.Add("query", result.String())
			finalUrl := baseUrl + "?" + params.Encode()
			resp, err := http.Get(finalUrl)
			if err != nil {
					fmt.Println("Error in sending request: \n" , err, "\nDebuging: url of request:\n", finalUrl)
					
			}
			// --------------

			defer resp.Body.Close()
			// Decoding json
			if err := json.NewDecoder(resp.Body).Decode(&tempStruct) ; err != nil {
					fmt.Println("Error in decoding json\n" , err, "\nDebuging: url of request:\n", finalUrl)
					
			}
			//--------------

			// Check for zero data in a query and return error 
			if len(tempStruct.Data.Result) == 0 {
				fmt.Printf("\n!! %s %s-%s", q.Label, podData.DeploymentName,podData.DeploymentNamespace)
				continue
			}
			//------------------------------------------------

			fmt.Print("\n#")
			// Handiling json data and create our struct
			if q.Label == "Avg" {
				for _, v := range tempStruct.Data.Result {
					val:= responseMap.PodData[v.Metric["pod"]]
					val.PodName = v.Metric["pod"]
					val.NodeName = v.Metric["node"]
					val.PodNamespace = podData.DeploymentNamespace
					if val.Value == nil {
						val.Value = map[string]string{}
					}
					val.Value[q.Label] = v.Value[1].(string)
					responseMap.PodData[v.Metric["pod"]] = val
					fmt.Print(".")
				}

			} else {
				for _, v := range tempStruct.Data.Result {
					val:= responseMap.PodData[v.Metric["pod"]]
					if val.Value == nil {
						val.PodName = v.Metric["pod"]
						val.NodeName = v.Metric["node"]
						val.PodNamespace = podData.DeploymentNamespace
						val.Value = map[string]string{}
					}
					val.Value[q.Label] = v.Value[1].(string)
					responseMap.PodData[v.Metric["pod"]] = val
					fmt.Print(".")
				}
				
			}
			//----------------------------------------------
		}
		
	}
	return responseMap , nil
}
