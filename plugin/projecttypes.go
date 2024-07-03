package plugin

type KubePodAndNodes struct {
	KubePod   Pod        `json:"pod"`
	KubeNodes []KubeNode `json:"nodes"`
}

type Pod struct {
	PodName      string        `json:"pod_name"`
	PodResources []PodResource `json:"required_resources"`
}
type PodResource struct {
	ResourceName   string  `json:"resource_name"`
	ResourceAmount float32 `json:"resource_amount"`
	ResourceUnit   string  `json:"resource_unit"`
}

type KubeNode struct {
	Name     string `json:"node_name"`
	NodeRank string `json:"node_rank"`
}

type KubeNodes struct {
	kube_nodes []KubeNode `json:"kube_nodes"`
}

func (kn *KubePodAndNodes) addNode(kubeNode KubeNode) {
	kn.KubeNodes = append(kn.KubeNodes, kubeNode)
}

func (box *Pod) AddPod(item PodResource) []PodResource {
	box.PodResources = append(box.PodResources, item)
	return box.PodResources
}
