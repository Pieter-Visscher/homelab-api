package handlers

import (
    "fmt"
		"net/http"
    "strings"
		"homelab/database"
)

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

	if exists, err := database.ClusterExists(clusterName); err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	} else if !exists && action != "provision" {
		http.Error(w, fmt.Sprintf("Cluster '%s' does not exist", clusterName), http.StatusNotFound)
		return
	}

	switch action {

	case "provision":
		err := database.CreateCluster(clusterName)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to provision cluster: %v", err), http.StatusInternalServerError)
			return
		}

	case "status":
		fmt.Fprintf(w, "Cluster '%s' is up and running!\n", clusterName)

	default:
		http.Error(w, fmt.Sprintf("unknow action '%s'", action), http.StatusBadRequest)
	}
}
