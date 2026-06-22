package main 

import (
	// export json
	"encoding/json"
	// export modul lainnya
	"fmt"
	"net/http"
)

// membuat package
type Package struct {
	Name string
	Price int 
	Description string
}



func createPackage(w http.ResponseWriter, r *http.Request){
	// buat variabel yang bertipe Package (Package -> dari struct)
	var pkg Package

	// akan mengisi strcut yang ada 
	err := json.NewDecoder(r.Body).Decode(&pkg)

	// jika ada error, maka akan mengembalikan nilai error yang ada 
	if err != nil {
		fmt.Fprint(w, "JSON tidak valid")
		return
	}

	// ngeprint hasil, utk mengembalikan hasil inputan
	fmt.Fprintf(
		w,
		"Nama: %s \n Harga: %d \n Deskripsi: %s",
		pkg.Name,
		pkg.Price,
		pkg.Description,
	)


}


func main(){
	port := "8000" 

	http.HandleFunc("/packages", createPackage)

	fmt.Printf(
		"Server running at http://localhost:%s\n",
		port,
	)
 
	http.ListenAndServe(":"+port, nil)
}
