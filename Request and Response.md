# Request and Response

request and response adalah perilaku awal yang menjadi fundamental terhadap apa yang dilakukan dalam backend suatu program, sehingga perlu memiliki pendalaman yang kuat terkait apa defenisi, tujuan, cara kerja hingga contoh-contoh yang ada pada Request dan Response

<br/>

## a. Request

**Request adalah permintaan yang dikirim oleh client kepada server**, client yang dimaksud bisa berupa browser, mobile app, aplikasi testing, dsbnyya

ketika client ingin mendapatkan data atau mengirimkan data, client bisa membuat request

**Tujuan dari Request** → Memberi tahu server atas behaviour apa yang ingin dilakukan client

#### Isi Request

> **trivia!**
manusia jika ingin melakukan “request” atau meminta sesuatu, pasti memiliki berbagai cara yang akan dilakukannya, manusia akan mencoba melakukan request terhadap suatu hal baik itu dengan cara A, atau cara B, atau cara lainnya tergantung dengan pertimbangan dari request yang ingin disampaikannya
> 

dalam konsep request terdapat beberapa bagian yang perlu diketahui yang biasanya dipakai dalam suatu program

```latex
**Request**
├── Method
├── URL
├── Header
└── Body
```

maka dari itu, dari empat element yang terdapat di request diatas akan dijelaskan lebih detail sebagai berikut ini:

1. **Method**
    
    method adalah jenis aksi yang client inginkan, umumnya ada beberapa method yang umum digunakan seperti **`GET`**, **`POST`**, **`PUT`**, dan **`DELETE`** , empat method diatas biasanya sering terlibat terkhususnya dalam logic operation CRUD (Create, Read, Update, Delete) dalam suatu program
    
    ```latex
    **Penjelasan Sederhana Method Request**
    GET     → ambil data
    POST    → buat data
    PUT     → ubah data
    DELETE  → hapus data
    ```
    
2. **URL**
    
    URL dalam request adalah suatu keterangan yang menjelaskan resource yang ingin diakses
    
    ```latex
    **Penjelasan Sederhana Method Request**
    - /users
    - kamar320.com/products
    - manten.id/packages
    ```
    
3. **Header**
    
    header adalah metadata mengenai request, metadata itu sendiri adalah informasi tambahan yang membantu server dalam memahami request
    
    ***contoh***: Authorization, Content-Type, Accept
    
4. **Body**
    
    body adalah data utama yang dikirim client, biasanya body digunakan saat client ingin melakukan request dengan method-method tertentu yang harus memiliki identitas terkait data yang ingin dikelola, biasanya method yang membutuhkan body saat digunakan yaitu **`POST`**, **`PUT`**, **`PATCH`**. method-method tersebut membutuhkan boody karena ada data yang ingin di proses

<br/>

## b. Response

**Response adalah balasan dari server terhadap request yang diterimanya**. setiap request biasanya menghasilkan satu response

**Tujuan dari Response** → Memberi tahu client perihal response atau tanggapan dari request yang ia lakukan

#### Isi Response

secara konsep, response memiliki tiga isi utama yang menjadikan acuan client dalam melihat tanggapan atas requestnnya

```latex
**Response**
├── Status Code
├── Header
└── Body
```

maka dari itu, dari tiga element yang terdapat di response diatas akan dijelaskan lebih detail sebagai berikut ini:

1. **Status Code**
    
    status code adalah code-code yang menunjukan hasil request, beberapa pattern code yang sering dilihat seperti:
    
    - 200 OK
    - 201 Created
    - 400 Bad Request
    - 401 Unauthorized
    - 404 Not Found
    500 Internal Server Error
2. **Header**
    
    header adalah metadata mengenai response, metadata itu sendiri adalah informasi tambahan yang membantu server dalam memahami request
    
    ***contoh***: Content-Type: application/json
    
3. **Body**
    
    body response adalah bagian yang berisi data yang dikirim kembali ke client
    
    **contoh**:
    
    ```latex
    {
      "message": "success"
    }
    ```
    
<br/>

---

#### Statement

> modul pembelajaran ini dibuat oleh benaya joshua dari kamar320 <br/>
**website**: [kamar320.com](https://www.kamar320.com/) <br/>
**instagram**: [@inside.kamar320](https://www.instagram.com/inside.kamar320/) <br/>
**email**: information@kamar320.com <br/>
>
