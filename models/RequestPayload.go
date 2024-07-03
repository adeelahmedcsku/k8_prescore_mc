package models

type Resource struct {
	ResourceName   string  `json:"resource_name"`
	ResourceAmount float64 `json:"resource_amount"`
	ResourceUnit   string  `json:"resource_unit"`
}

type Pod struct {
	PodName           string     `json:"pod_name"`
	RequiredResources []Resource `json:"required_resources"`
}

type Node struct {
	NodeName string `json:"node_name"`
	NodeRank string `json:"node_rank"`
}

type RequestPayload struct {
	Pod   Pod    `json:"pod"`
	Nodes []Node `json:"nodes"`
}
