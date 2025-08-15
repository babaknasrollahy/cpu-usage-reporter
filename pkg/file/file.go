package file

import (
	"bufio"
	"fmt"
	"os"
	"podUsageReporter/pkg/model"
)


func ReadFile(file string) ([]string ,error) {
	result := []string{}
	f , err := os.Open(file)
	if err != nil {
		err = fmt.Errorf("%w" , err)
		return nil , err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		result = append(result, scanner.Text())
	}
	return result , nil
}


func CreatePodBaseCsvFile(f string , list *model.PrometheusResponseList) error {
	file, err := os.OpenFile(f, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil{
		return fmt.Errorf("Error in opening file for write !!")
	}
	defer file.Close()
	file.WriteString("pod_name,pod_namespace,node_name,cpu_avg(24h),cpu_max(24h),cpu_request,cpu_limit" + "\n")
	for _, v := range *list {
		data := fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s",
		v.PodName,
		v.PodNamespace,
		v.NodeName,
		v.Value["Avg"],
		v.Value["Max"],
		v.Value["Request"],
		v.Value["Limit"])
		_ , err = file.WriteString(data + "\n")
		if err != nil {
			err = fmt.Errorf("%w" , err)
			return err
		}
	}
	lineCount := len(*list) +1 
	sumLine := fmt.Sprintf("SUM,_,_,=SUM(D2:D%d),=SUM(E2:E%d),=SUM(F2:F%d),=SUM(G2:G%d)" , lineCount, lineCount, lineCount , lineCount)
	file.WriteString(sumLine)
	return nil
}

func CreateNodeBaseCsvFile(f  string , d *model.NodeBaseReportList) error {
	file, err := os.OpenFile(f , os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		err = fmt.Errorf("There was a problem in opening file!!\n%w" , err)
		return err
	}
	defer file.Close()
	file.WriteString("node_name,cpu_avg(24h),cpu_max(24h),cpu_request,cpu_limit" + "\n")
	for _, v := range *d {
		data := fmt.Sprintf("%s,%s,%s,%s,%s",
		v.NodeName,
		v.Value["Avg"],
		v.Value["Max"],
		v.Value["Request"],
		v.Value["Limit"])
		_ , err = file.WriteString(data +"\n")
		if err != nil {
			err = fmt.Errorf("There was a prolem in writing data in node base csv !!\n%w", err)
			return err
		}
	}
	lineCount := len(*d) + 1 
	sumLine := fmt.Sprintf("SUM,=SUM(B2:B%d),=SUM(C2:C%d),=SUM(D2:D%d),=SUM(E2:E%d)" , lineCount, lineCount, lineCount , lineCount)
	file.WriteString(sumLine)
	return nil
	
}


func CreateDepBaseCsvFile(f  string , d *model.DeploymentBaseReportList) error {
	file, err := os.OpenFile(f , os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		err = fmt.Errorf("There was a problem in opening file!!\n%w" , err)
		return err
	}
	defer file.Close()
	file.WriteString("deployment_name,cpu_avg(24h),cpu_max(24h),cpu_request,cpu_limit" + "\n")
	for _, v := range *d {
		data := fmt.Sprintf("%s,%s,%s,%s,%s",
		v.DeploymentName,
		v.Value["Avg"],
		v.Value["Max"],
		v.Value["Request"],
		v.Value["Limit"])
		_ , err = file.WriteString(data +"\n")
		if err != nil {
			err = fmt.Errorf("There was a prolem in writing data in node base csv !!\n%w", err)
			return err
		}
	}
	lineCount := len(*d) +1 
	sumLine := fmt.Sprintf("SUM,=SUM(B2:B%d),=SUM(C2:C%d),=SUM(D2:D%d),=SUM(E2:E%d)" , lineCount, lineCount, lineCount , lineCount)
	file.WriteString(sumLine)
	return nil
	
}