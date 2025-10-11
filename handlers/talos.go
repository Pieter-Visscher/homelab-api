package handlers

import (
    "fmt"
    "net/http"
    "strings"
)

var clusters = []string{"alpha", "beta", "gamma"}

func TalosHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	// Trim the prefix to get the rest of the path
	path := strings.TrimPrefix(r.URL.Path, "/talos/")
	parts := strings.Split(path, "/")

	if len(parts) < 2 {
		http.Error(w, "invalid path, expected /talos/{cluster}/deploy", http.StatusBadRequest)
		return
	}

	clusterName := parts[0]
	action := parts[1]

	if action == "provision" {
		clusters = append(clusters, clusterName)
		fmt.Fprintf(w, "Cluster '%s' provisioned!\n", clusterName)
		return
	}

	if !clusterExists(clusterName) {
		http.Error(w, fmt.Sprintf("Cluster '%s' does not exist", clusterName), http.StatusNotFound)
		return
	}

	switch action {
	case "status":
		fmt.Fprintf(w, "Cluster '%s' is up and running!\n", clusterName)

	default:
		http.Error(w, fmt.Sprintf("unknow action '%s'", action), http.StatusBadRequest)
	}
}

func clusterExists(name string) bool {
	for _, c := range clusters {
		if c == name {
			return true
		}
	}
	return false
}
