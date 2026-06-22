# Wedding Package API

Membuat REST API sederhana menggunakan Go (Golang) tanpa framework

### Features

- POST Package
- JSON Request Body
- JSON Decode ke Struct
- HTTP Routing
- Request & Response Handling

<br/>

### Run Project

```bash
go run main.go
```

Server akan berjalan di:

```text
http://localhost:8000
```


<br/>


## Endpoint

#### Create Package

**Method**

```http
POST /packages
```

#### Request Body

```json
{
  "Name": "Gold Package",
  "Price": 25000000,
  "Description": "Wedding package for 500 guests"
}
```

#### Response

```text
Nama: Gold Package
Harga: 25000000
Deskripsi: Wedding package for 500 guests
```

<br/>


## Project Structure

```text
wedding-api
└── main.go
```


<br/>



## Learning Topics
HTTP Server, Routing, Request, Response, Request Body, JSON Decoder, Struct, Pointer Basics

<br/>


## FAQ

<details>
<summary> 1. Apa itu API? </summary>
API adalah perantara komunikasi antara client dan server
</details>

<details>
<summary> 2. Apa itu Request? </summary>
Request adalah permintaan yang dikirim client ke server, request  biasanya berisi method, URL, header hingaa body
</details>

<details>
  <summary>3. Apa itu w <code>http.ResponseWriter</code> si http itu</summary>

  `http.ResponseWriter` adalah sebuah *interface* dalam bahasa pemrograman Go (Golang). 
  
  Fungsinya adalah untuk membangun dan mengirimkan respons HTTP kembali ke *client* (seperti browser). Kamu bisa menggunakannya untuk:
  - Menulis status code (contoh: 200 OK, 404 Not Found).
  - Mengirim data dalam bentuk teks, HTML, atau JSON.
  - Mengatur *header* HTTP (seperti Content-Type).
</details>

<details>
  <summary>4. Apa itu r <code>*http.Request</code>?</summary>

  `r` berisi semua informasi request yang dikirim client.
  
  Contohnya:
  - `r.Method`
  - `r.URL.Path`
  - `r.Body`
</details>

<details>
  <summary>5. Apa perbedaan <code>w</code> dan <code>r</code>?</summary>

  - `w` = menulis response
  - `r` = membaca request
</details>

<details>
  <summary>6. Apa itu HTTP Method?</summary>

  HTTP Method adalah cara client memberi tahu server aksi yang ingin dilakukan.
  
  Contoh:
  - `GET`
  - `POST`
  - `PUT`
  - `DELETE`
</details>

<details>
  <summary>7. Apa fungsi GET?</summary>

  `GET` digunakan untuk mengambil data.
  
  Contoh:  
  `GET /packages`  
  Artinya: Ambil semua package
</details>

<details>
  <summary>8. Apa fungsi POST?</summary>

  `POST` digunakan untuk membuat data baru.
  
  Contoh:  
  `POST /packages`
</details>

<details>
  <summary>9. Apa fungsi PUT?</summary>

  `PUT` digunakan untuk mengubah data yang sudah ada.
  
  Contoh:  
  `PUT /packages/1`
</details>

<details>
  <summary>10. Apa fungsi DELETE?</summary>

  `DELETE` digunakan untuk menghapus data.
  
  Contoh:  
  `DELETE /packages/1`
</details>

<details>
  <summary>11. Apa hubungan CRUD dengan HTTP Method?</summary>

  - **Create** -> `POST`
  - **Read** -> `GET`
  - **Update** -> `PUT`
  - **Delete** -> `DELETE`
</details>

<details>
  <summary>12. Apa itu Resource?</summary>

  Resource adalah data yang direpresentasikan oleh URL.
  
  Contoh:
  - `/packages` berarti: semua package
  - `/packages/1` berarti: package dengan ID 1
</details>

<details>
  <summary>13. Apa perbedaan <code>/packages</code> dan <code>/packages/1</code>?</summary>

  - `/packages` mengacu ke kumpulan data.
  - `/packages/1` mengacu ke satu data spesifik.
</details>

<details>
  <summary>14. Apa itu Query Parameter?</summary>

  Query Parameter adalah informasi tambahan pada URL.
  
  Contoh:
  - `/packages?page=2`
  - `/packages?search=gold`
  
  Biasanya digunakan untuk:
  - search
  - filter
  - sort
  - pagination
</details>

<details>
  <summary>15. Apa perbedaan Path Parameter dan Query Parameter?</summary>

  - **Path:** `/packages/10` (mengacu ke resource tertentu)
  - **Query:** `/packages?id=10` (digunakan untuk filter atau parameter tambahan)
</details>

<details>
  <summary>16. Apa itu Request Body?</summary>

  Body adalah bagian request yang membawa data dari client ke server.
  
  Contoh:
  ```json
  {
    "Name": "Gold Package",
    "Price": 25000000
  }
  ```
</details>

<details>
  <summary>17. Kenapa POST biasanya memiliki Body?</summary>

  Karena `POST` digunakan untuk membuat data. Server perlu tahu data apa yang ingin dibuat.
</details>

<details>
  <summary>18. Kenapa GET biasanya tidak menggunakan Body?</summary>

  Karena `GET` biasanya hanya meminta data. Tidak ada data baru yang perlu dikirim.
</details>

<details>
  <summary>19. Apa itu <code>r.Body</code>?</summary>

  `r.Body` adalah tempat Go menyimpan data yang dikirim client.
  
  Contoh: Data JSON dari client akan masuk ke dalam `r.Body`.
</details>

<details>
  <summary>20. Kenapa <code>r.Body</code> bukan string?</summary>

  Karena Go tidak tahu format data yang dikirim oleh client, apakah berupa:
  - JSON
  - XML
  - File / Image / Video
  
  Maka dari itu, Go memberikan `r.Body` sebagai **stream data** (aliran data mentah).
</details>

<details>
  <summary>21. Kenapa harus memakai <code>io.ReadAll(r.Body)</code>?</summary>

  Karena `r.Body` masih berupa stream data mentah, sehingga kita harus membacanya terlebih dahulu agar bisa diolah.
</details>

<details>
  <summary>22. Hasil <code>io.ReadAll(r.Body)</code> bertipe apa?</summary>

  Bertiype `[]byte` (slice of bytes), **bukan** berbentuk `string`.
</details>

<details>
  <summary>23. Apa itu Struct?</summary>

  Struct adalah cara Go mengelompokkan beberapa data menjadi satu object.
  
  Contoh:
  ```go
  type Package struct {
      Name        string
      Price       int
      Description string
  }
  ```
</details>

<details>
  <summary>24. Kenapa JSON lebih baik daripada text biasa?</summary>

  Karena JSON memiliki pasangan `key -> value`.
  
  Contoh:
  ```json
  {
    "Name": "Gold Package",
    "Price": 25000000
  }
  ```
  Dengan format ini, server bisa langsung mendeteksi bahwa nilai dari `Name` adalah "Gold Package" dan `Price` adalah 25000000.
</details>

<details>
  <summary>25. Apa fungsi <code>json.NewDecoder(r.Body).Decode(...)</code>?</summary>

  Fungsinya untuk mengubah data JSON (dari client) menjadi bentuk **Struct Go**.
  
  Contoh:
  ```json
  {"Name": "Gold Package"}
  ```
  Diubah oleh fungsi decode menjadi:
  ```go
  Package{ Name: "Gold Package" }
  ```
</details>

<details>
  <summary>26. Apa itu Pointer?</summary>

  Pointer adalah alamat memori suatu variabel. Operator `&` digunakan untuk mengambil alamat memori tersebut.
</details>

<details>
  <summary>27. Apa bedanya <code>pkg</code> dan <code>&pkg</code>?</summary>

  - `pkg` = isi dari object tersebut.
  - `&pkg` = alamat memori tempat object tersebut disimpan.
</details>

<details>
  <summary>28. Kenapa Decode menggunakan <code>&pkg</code>?</summary>

  Karena fungsi `Decode` perlu mengubah data pada object asli di memori. Jika kamu hanya memasukkan `Decode(pkg)`, fungsi tersebut hanya akan menerima **salinan (copy)** nilainya saja, sehingga perubahan tidak akan tersimpan pada object asli.
</details>

<details>
  <summary>29. Apa yang sudah berhasil kita buat?</summary>

  Saat ini API sudah bisa:
  - [x] HTTP Server
  - [x] Routing
  - [x] POST Request
  - [x] Request Body
  - [x] JSON Decode
  - [x] Struct
  - [x] Pointer dasar
  - [x] Response

  **Langkah berikutnya:**
  - [ ] Menyimpan data ke slice
  - [ ] GET all packages
  - [ ] GET package by ID
  - [ ] PUT package
  - [ ] DELETE package

  **Materi lanjutan setelahnya:**
  - File JSON Database
  - Middleware
  - Authentication & Authorization (JWT)
  - Router & Framework (Gin/Fiber)
  - Database SQL
</details>




<br/>

#### Statement

> modul pembelajaran ini dibuat oleh benaya joshua dari kamar320 <br/>
**website**: [kamar320.com](https://www.kamar320.com/) <br/>
**instagram**: [@inside.kamar320](https://www.instagram.com/inside.kamar320/) <br/>
**email**: information@kamar320.com <br/>
>
