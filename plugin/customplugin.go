package plugin

import (
	"context"
	controllers "custom/prescore/plugin/controllers"
	"encoding/json"
	"log"

	"github.com/gin-gonic/gin"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/kubernetes/pkg/scheduler/framework"
)

// Name is the name of the plugin used in the plugin registry and configurations.

const Name = "custom-prescore-plugin"

type custom_prescore_plugin struct{}

var _ framework.PreScorePlugin = &custom_prescore_plugin{}

// New initializes a new plugin and returns it.
func New(_ runtime.Object, _ framework.Handle) (framework.Plugin, error) {
	return &custom_prescore_plugin{}, nil
}

// Name returns name of the plugin.
func (pl *custom_prescore_plugin) Name() string {
	return Name
}

func (pl *custom_prescore_plugin) PreScore(ctx context.Context, state *framework.CycleState, pod *v1.Pod, nodes []*v1.Node) *framework.Status {
	var res v1.ResourceList
	log.Println("The plugin Prescore started!")
	log.Println("Nodes:.....")
	log.Println(nodes)
	log.Println("Nodes names")
	//kube_nodes := KubeNodes{}
	pod_resource := PodResource{}
	//pod_resourcesList := []PodResource{}
	kube_pods_nodes := KubePodAndNodes{}
	pods := Pod{}
	for _, node := range nodes {
		kubeNode := KubeNode{}
		log.Println("Node: " + node.Name)
		//n := kubeNode{Name: node.Name}
		kubeNode.Name = node.Name
		kubeNode.NodeRank = "0"
		kube_pods_nodes.addNode(kubeNode)
		//kube_nodes = append(kube_nodes, n)
	}
	log.Println("kube_nodes Object")
	log.Println(kube_pods_nodes.KubeNodes)
	log.Println("Finished the nodes")
	log.Println("PODS: ")
	log.Println(pod)
	log.Println("Finished the Pod")
	log.Println("Pod container ")
	log.Println(pod.Spec.Containers)
	log.Println("Pod Requested Resources ")
	log.Println(pod.Spec.Containers[0].Resources.Requests)
	res = pod.Spec.Containers[0].Resources.Requests
	if len(res) > 0 {
		// do what you want
		log.Println("Pod contains the request resources")
		//pod.Spec.Containers[0].Resources.Requests.Cpu().
		log.Println("CPU request resources")
		pod_resource.ResourceName = v1.ResourceCPU.String()
		pod_resource.ResourceAmount = float32(pod.Spec.Containers[0].Resources.Requests.Cpu().AsApproximateFloat64())
		pod_resource.ResourceUnit = string(pod.Spec.Containers[0].Resources.Requests.Cpu().Format)
		pods.PodResources = pods.AddPod(pod_resource)
		log.Println("Memory request resources")
		pod_resource = PodResource{}
		pod_resource.ResourceName = v1.ResourceMemory.String()
		pod_resource.ResourceAmount = float32(pod.Spec.Containers[0].Resources.Requests.Memory().AsApproximateFloat64())
		pod_resource.ResourceUnit = string(pod.Spec.Containers[0].Resources.Requests.Memory().Format)
		pods.PodResources = pods.AddPod(pod_resource)
		log.Println("ephemeral-storage request resources")
		pod_resource = PodResource{}
		pod_resource.ResourceName = v1.ResourceEphemeralStorage.String()
		pod_resource.ResourceAmount = float32(pod.Spec.Containers[0].Resources.Requests.StorageEphemeral().AsApproximateFloat64())
		pod_resource.ResourceUnit = string(pod.Spec.Containers[0].Resources.Requests.StorageEphemeral().Format)
		pods.PodResources = pods.AddPod(pod_resource)
		//pod.Spec.Containers[0].Resources.Requests.ResourceName
	} else {

		log.Println("Pod doesnot contains any pod request resources")
		log.Println("CPU request resources")
		pod_resource.ResourceName = v1.ResourceCPU.String()
		pod_resource.ResourceAmount = 0.0
		pod_resource.ResourceUnit = "m"
		log.Println("Memory request resources")
		pod_resource.ResourceName = v1.ResourceMemory.String()
		pod_resource.ResourceAmount = 0.0
		pod_resource.ResourceUnit = "Mi"
		log.Println("ephemeral-storage request resources")
		pod_resource.ResourceName = v1.ResourceEphemeralStorage.String()
		pod_resource.ResourceAmount = 0.0
		pod_resource.ResourceUnit = "Gi"
	}
	pods.PodName = pod.Name
	//pods.PodResources = pod_resource
	//kube_pods_nodes.KubeNodes = kube_nodes
	kube_pods_nodes.KubePod = pods

	log.Println("The Object created is kube_pods_nodes ")
	log.Println(kube_pods_nodes)
	kube_pods_nodes_json, err := json.Marshal(kube_pods_nodes)
	if err != nil {
		log.Println(err)

	}

	log.Println("The Json Object is ")
	log.Println(string(kube_pods_nodes_json))
	// for _, container := range pod.Spec.Containers {

	// }

	// Calling the third party API
	router := gin.Default()
	router.POST("/call-api", controllers.CallAPIHandler)

	return framework.NewStatus(framework.Success, "PreScore  is our pod: "+pod.Name)

}
