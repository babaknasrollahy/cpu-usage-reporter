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
	// "strconv"
	"text/template"
)



func main(){
	// Getting file name form user
	inputFileName, outputFileName, err := userInput.GetFileName()
	if err != nil{
		fmt.Println("Error input user data :\n",err)
		return
	}
	// -------------------------
	var querys model.QueriesList
	querys = append(querys,
		 model.Queries{Label: "Avg" , Query: `sum(rate(container_cpu_usage_seconds_total{namespace="{{ .PodNamespace }}", pod="{{ .PodName }}", image!="", container!=""}[24h])) by (container)`} ,
		 model.Queries{Label: "Max" , Query: `max_over_time(rate(container_cpu_usage_seconds_total{namespace="{{ .PodNamespace }}", pod="{{ .PodName }}", image!="", container!=""}[1m])[24h:])`} ,
		 model.Queries{Label: "Request" , Query: `sum(kube_pod_container_resource_requests{namespace="{{ .PodNamespace }}", pod="{{ .PodName }}", resource="cpu"}) by (container)`} ,
		 model.Queries{Label: "Limit" , Query: `sum(kube_pod_container_resource_limits{namespace="{{ .PodNamespace }}", pod="{{ .PodName }}", resource="cpu"}) by (container)`} ,
    )
	// querys := queries{ Label:
	// 	`sum(rate(container_cpu_usage_seconds_total{namespace="{{ .PodNamespace }}", pod="{{ .PodName }}", image!="", container!=""}[24h])) by (container)`,
	// 	`max_over_time(rate(container_cpu_usage_seconds_total{namespace="{{ .PodNamespace }}", pod="{{ .PodName }}", image!="", container!=""}[1m])[24h:])`,
	// 	`sum(kube_pod_container_resource_requests{namespace="{{ .PodNamespace }}", pod="{{ .PodName }}", resource="cpu"}) by (container)`,
	// 	`sum(kube_pod_container_resource_limits{namespace="{{ .PodNamespace }}", pod="{{ .PodName }}", resource="cpu"}) by (container)`,
	// 	}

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
	responseList , err := requestAndGetData(&dataList , &querys)
	if err != nil {
		fmt.Println("Error in CreatingPrometheusReport . " , err)
		return
	}
	// ---------------------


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


	// test, _:= model.CreateNodeBaseReport(responseList)
	var nodeBaseObj model.NodeBaseReportList
	nodeBaseObj.CreateNodeBaseReport(responseList)
	file.CreateNodeBaseCsvFile("node_base_"+outputFileName , &nodeBaseObj)
	if err != nil {
		fmt.Println("Error in creating node base csv :\n", err)
		return
	}

	// 
	var depBaseObj model.DeploymentBaseReportList
	depBaseObj.CreateDeployemntBaseReport(responseList)
	file.CreateDepBaseCsvFile("deployment_base_"+ outputFileName, &depBaseObj)
	fmt.Println("\nResult created successfully :)")
	return

}






func requestAndGetData(d *model.InitDataList , qu *model.QueriesList) (model.PrometheusResponseList , error){

	var responseList model.PrometheusResponseList
	for _, podData := range *d {
		var status string = "."
		var promData model.PrometheusResponse
		promData.PodName = podData.PodName
		promData.PodNamespace = podData.PodNamespace
		promData.NodeName = podData.NodeName
		promData.Value = map[string]string{}
		for _, q := range *qu {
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

			temp , err := template.New("query").Parse(q.Query)
			if err != nil {
				fmt.Println("Error in parse query !!\n" , err)
				return nil,  err
			}
			var result bytes.Buffer
			temp.Execute(&result , podData)
			baseUrl := "<your_prometheus_url>/api/v1/query"
			params := url.Values{}
			params.Add("query", result.String())
			finalUrl := baseUrl + "?" + params.Encode()
			resp, err := http.Get(finalUrl)
			if err != nil {
				fmt.Println("Error in sending request: \n" , err, "\nDebuging: url of request:\n", finalUrl)
				continue
			}
			defer resp.Body.Close()
			
			if err := json.NewDecoder(resp.Body).Decode(&tempStruct) ; err != nil {
				fmt.Println("Error in decoding json\n" , err, "\nDebuging: url of request:\n", finalUrl)
				continue
			}
			if len(tempStruct.Data.Result) != 0 {
			promData.Value[q.Label] = tempStruct.Data.Result[0].Value[1].(string)
			} else {
				promData.Value[q.Label] = "None"
				status = "!"

			}
	
		
		}
		responseList = append(responseList, promData)
		fmt.Print(status)
	}
	return responseList , nil
}
