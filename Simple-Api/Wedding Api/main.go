package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Struct Package
type Package struct {
	ID          int
	Name        string
	Price       int
	Description string
}

// Database sementara (memory)
var packages []Package

// CREATE PACKAGE
// POST /packages
func createPackage(w http.ResponseWriter, r *http.Request,) {
	var pkg Package

	err := json.NewDecoder(r.Body).Decode(&pkg)

	if err != nil {
		fmt.Fprint(
			w,
			"JSON tidak valid",
		)
		return
	}

	pkg.ID = len(packages) + 1

	packages = append(packages, pkg)

	fmt.Fprintf(
		w,
		"Package berhasil dibuat dengan ID %d",
		pkg.ID,
	)
}

// GET ALL PACKAGES
// GET /packages
func getPackages( w http.ResponseWriter, r *http.Request,) {

	json.NewEncoder(w).Encode(packages)
}

// GET PACKAGE BY ID
// GET /packages/:id
func getPackagesById( w http.ResponseWriter,r *http.Request,) {

	path := r.URL.Path
	parts := strings.Split(path, "/")
	idStr := parts[2]

	id, err := strconv.Atoi(idStr)

	if err != nil {
		fmt.Fprint(
			w,
			"ID tidak valid",
		)
		return
	}

	for _, pkg := range packages {

		if pkg.ID == id {

			json.NewEncoder(w).Encode(pkg)

			return
		}
	}

	fmt.Fprint(
		w,
		"Package tidak ditemukan",
	)
}

// UPDATE PACKAGE
// PUT /packages/:id
func updatePackages(w http.ResponseWriter,r *http.Request,) {

	var updatedPkg Package
	path := r.URL.Path
	parts := strings.Split(path, "/")
	idStr := parts[2]
	id, err := strconv.Atoi(idStr)

	if err != nil {
		fmt.Fprint(
			w,
			"ID tidak valid",
		)
		return
	}

	err = json.NewDecoder(r.Body).Decode(&updatedPkg)

	if err != nil {
		fmt.Fprint(
			w,
			"JSON tidak valid",
		)
		return
	}

	for i, pkg := range packages {

		if pkg.ID == id {

			packages[i].Name = updatedPkg.Name
			packages[i].Price = updatedPkg.Price
			packages[i].Description = updatedPkg.Description

			fmt.Fprintf(
				w,
				"Package %d berhasil diupdate",
				id,
			)

			return
		}
	}

	fmt.Fprint(
		w,
		"Package tidak ditemukan",
	)
}


func deletePackages(w http.ResponseWriter, r *http.Request){

	path := r.URL.Path
	parts := strings.Split(path, "/")
	idStr := parts[2]
	id, err := strconv.Atoi(idStr)

	if err != nil {
		fmt.Fprint(
			w,
			"ID tidak valid",
		)
		return
	}

	for i, pkg := range packages{
		if pkg.ID == id{
			packages = append(
				packages[:i],
				packages[i+1:]...,
			)

			fmt.Fprintf(
				w,
				"Package %d berhasil dihapus",
				id,
			)
			return
		}
	}

	fmt.Fprint(
		w,
		"Package tidak ditemukan",
	)
}



// HANDLER /packages
func packagesHa ndler(w http.ResponseWriter,r *http.Request,) {

	switch r.Method {

	case http.MethodGet:
		getPackages(w, r)

	case http.MethodPost:
		createPackage(w, r)

	default:
		fmt.Fprint(
			w,
			"Method tidak diizinkan",
		)
	}
}

// HANDLER /packages/:id
func packageByIDHandler(w http.ResponseWriter, r *http.Request,) {

	switch r.Method {

	case http.MethodGet:
		getPackagesById(w, r)

	case http.MethodPut:
		updatePackages(w, r)

	case http.MethodDelete:
		deletePackages(w, r)

	default:
		fmt.Fprint(
			w,
			"Method tidak diizinkan",
		)
	}
}

// MAIN
func main() {

	port := "8000"

	http.HandleFunc("/packages", packagesHandler,)

	http.HandleFunc("/packages/", packageByIDHandler,)

	fmt.Printf("Server running at http://localhost:%s\n", port,)

	err := http.ListenAndServe(
		":"+port,
		nil,
	)

	if err != nil {
		fmt.Println(err)
	}
}
