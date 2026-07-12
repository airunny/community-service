package k8s

import (
	k8s "k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func NewInClusterClient() (*k8s.Clientset, error) {
	kubeConfig, err := rest.InClusterConfig()
	if err != nil {
		panic(err)
	}
	return k8s.NewForConfig(kubeConfig)
}
