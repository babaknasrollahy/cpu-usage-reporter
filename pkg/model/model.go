package model

type Queries struct {
	Label string
	Query string
}
type QueriesList []Queries

type InitData struct {
	DeploymentNamespace string
	DeploymentName     string
}
type InitDataList []InitData

type PrometheusResponse struct {
	PodName      string `json:"-"`
	NodeName     string `json:"-"`
	PodNamespace string `json:"-"`
	Value        map[string]string
}
type PrometheusResponseList []PrometheusResponse

type PodDataValue struct {
	PodName      string
	NodeName     string
	PodNamespace string
	Value        map[string]string
}
type PodBaseReport struct {
	PodData map[string]PrometheusResponse
}

type NodeBaseReport struct {
	NodeName string
	Value    map[string]string
}
type NodeBaseReportList []NodeBaseReport

type DeploymentBaseReport struct {
	DeploymentName string
	Value          map[string]string
}
type DeploymentBaseReportList []DeploymentBaseReport
