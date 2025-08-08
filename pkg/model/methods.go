package model

import (
	"sort"
	"strconv"
	"strings"
)

func (i *InitDataList) CreateInitData(lines *[]string) {
	for _, line := range *lines {
		tmp := strings.Split(line, "---")
		*i = append(*i, InitData{
			PodNamespace: tmp[0],
			NodeName:     tmp[1],
			PodName:      tmp[2],
		},
		)
	}
}

func (nodeList *NodeBaseReportList) CreateNodeBaseReport(promData PrometheusResponseList) error {
	var tempNodeName string
	var avg float64
	var max float64
	var request float64
	var limit float64
	defer func ()  {
		*nodeList = append(*nodeList , NodeBaseReport{
			NodeName: tempNodeName,
			Value: map[string]string{
				"Avg": strconv.FormatFloat(avg, 'f', -1, 64),
				"Max": strconv.FormatFloat(max, 'f', -1, 64),
				"Request": strconv.FormatFloat(request, 'f', 3, 64),
				"Limit": strconv.FormatFloat(limit, 'f', 3, 64),
			},
		},
		)
	}()
	for _,v :=  range promData {
		if tempNodeName == "" {
			tempNodeName = v.NodeName
			avg, _ = strconv.ParseFloat(v.Value["Avg"], 64)
			max, _ = strconv.ParseFloat(v.Value["Max"], 64)
			request, _ = strconv.ParseFloat(v.Value["Request"], 64)
			limit, _ = strconv.ParseFloat(v.Value["Limit"], 64)
			continue
		}
		if v.NodeName != tempNodeName {
			*nodeList = append(*nodeList , NodeBaseReport{
				NodeName: tempNodeName,
				Value: map[string]string{
					"Avg": strconv.FormatFloat(avg, 'f', -1, 64),
					"Max": strconv.FormatFloat(max, 'f', -1, 64),
					"Request": strconv.FormatFloat(request, 'f', 3, 64),
					"Limit": strconv.FormatFloat(limit, 'f', 3, 64),
				},
			},
			)
			tempNodeName = v.NodeName
			avg, _ = strconv.ParseFloat(v.Value["Avg"], 64)
			max, _ = strconv.ParseFloat(v.Value["Max"], 64)
			request, _ = strconv.ParseFloat(v.Value["Request"], 64)
			limit, _ = strconv.ParseFloat(v.Value["Limit"], 64)
			continue
			// tempValue = nil
			// tempValue = append(tempValue , map[string]float64{"avg": 0} , map[string]float64{"max":0}, map[string]float64{"request":0}, map[string]float64{"limit":0} )
		} else {
			newAvg , _ := strconv.ParseFloat(v.Value["Avg"], 64)
			avg += newAvg

			newMax , _ := strconv.ParseFloat(v.Value["Max"], 64)
			max += newMax

			newRequest , _ := strconv.ParseFloat(v.Value["Request"], 64)
			request += newRequest

			newLimit , _ := strconv.ParseFloat(v.Value["Limit"], 64)
			limit += newLimit
		}

	}
	return nil

}

//
func (dpList *DeploymentBaseReportList) CreateDeployemntBaseReport(promData PrometheusResponseList) error {
	sort.Slice(promData, func(i, j int) bool {
		return promData[i].PodName < promData[j].PodName
	})
	// fmt.Println(promData)
	var deploymentName string
	var avg float64
	var max float64
	var request float64
	var limit float64
	defer func ()  {
		*dpList = append(*dpList , DeploymentBaseReport{
			DeploymentName: deploymentName,
			Value: map[string]string{
				"Avg": strconv.FormatFloat(avg, 'f', -1, 64),
				"Max": strconv.FormatFloat(max, 'f', -1, 64),
				"Request": strconv.FormatFloat(request, 'f', 3, 64),
				"Limit": strconv.FormatFloat(limit, 'f', 3, 64),
			},
		},
		)
	}()
	for _, v := range promData {
		if deploymentName == "" {
			deploymentName = deploymentNameFixer(v.PodName)
			avg, _ = strconv.ParseFloat(v.Value["Avg"], 64)
			max, _  = strconv.ParseFloat(v.Value["Max"], 64)
			request, _  = strconv.ParseFloat(v.Value["Request"], 64)
			limit, _  = strconv.ParseFloat(v.Value["Limit"], 64)
			continue
		}
		if deploymentName != deploymentNameFixer(v.PodName) {
			*dpList = append(*dpList , DeploymentBaseReport{
				DeploymentName: deploymentName,
				Value: map[string]string{
					"Avg": strconv.FormatFloat(avg, 'f', -1, 64),
					"Max": strconv.FormatFloat(max, 'f', -1, 64),
					"Request": strconv.FormatFloat(request, 'f', 3, 64),
					"Limit": strconv.FormatFloat(limit, 'f', 3, 64),
				},
			},
			)
			deploymentName = deploymentNameFixer(v.PodName)
			avg, _ = strconv.ParseFloat(v.Value["Avg"], 64)
			max, _ = strconv.ParseFloat(v.Value["Max"], 64)
			request, _ = strconv.ParseFloat(v.Value["Request"], 64)
			limit, _ = strconv.ParseFloat(v.Value["Limit"], 64)
			continue
		} else {
				newAvg , _ := strconv.ParseFloat(v.Value["Avg"], 64)
				avg += newAvg
	
				newMax , _ := strconv.ParseFloat(v.Value["Max"], 64)
				max += newMax
	
				newRequest , _ := strconv.ParseFloat(v.Value["Request"], 64)
				request += newRequest
	
				newLimit , _ := strconv.ParseFloat(v.Value["Limit"], 64)
				limit += newLimit
				continue
		}
	}
	return nil
}


func deploymentNameFixer(pname string) string {
	name := strings.Split(pname, "-")
	if len(name) == 3 {
	
	} else if len(name) == 4 {
		name = name[:len(name)-1]
	} else if len(name) <= 5 {
		name = name[:len(name)-2]
	}
	dname := strings.Join(name, "-")
	return dname
}

