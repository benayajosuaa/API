# Wedding Package API

Building a simple REST API using Go (Golang) without any framework.

### Features

* POST Package
* JSON Request Body
* JSON Decode into Struct
* HTTP Routing
* Request & Response Handling

<br/>

### Run Project

```bash
go run main.go
```

The server will run at:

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
Name: Gold Package
Price: 25000000
Description: Wedding package for 500 guests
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
<summary> 1. What is an API? </summary>

An API is an intermediary that enables communication between a client and a server.

</details>

<details>
<summary> 2. What is a Request? </summary>

A request is a message sent from a client to a server. A request typically contains a method, URL, headers, and a body.

</details>

<details>
  <summary>3. What is <code>http.ResponseWriter</code>?</summary>

<code>http.ResponseWriter</code> is an interface in the Go programming language (Golang).

Its purpose is to build and send HTTP responses back to the client (such as a browser). You can use it to:

* Write HTTP status codes (e.g., 200 OK, 404 Not Found).
* Send data in the form of text, HTML, or JSON.
* Configure HTTP headers (such as Content-Type).

</details>

<details>
  <summary>4. What is <code>r *http.Request</code>?</summary>

<code>r</code> contains all information about the request sent by the client.

Examples:

* <code>r.Method</code>
* <code>r.URL.Path</code>
* <code>r.Body</code>

</details>

<details>
  <summary>5. What is the difference between <code>w</code> and <code>r</code>?</summary>

* <code>w</code> = writes the response
* <code>r</code> = reads the request

</details>

<details>
  <summary>6. What is an HTTP Method?</summary>

An HTTP Method is a way for a client to tell the server what action it wants to perform.

Examples:

* <code>GET</code>
* <code>POST</code>
* <code>PUT</code>
* <code>DELETE</code>

</details>

<details>
  <summary>7. What is GET used for?</summary>

<code>GET</code> is used to retrieve data.

Example:

<code>GET /packages</code>

Meaning: Retrieve all packages.

</details>

<details>
  <summary>8. What is POST used for?</summary>

<code>POST</code> is used to create new data.

Example:

<code>POST /packages</code>

</details>

<details>
  <summary>9. What is PUT used for?</summary>

<code>PUT</code> is used to update existing data.

Example:

<code>PUT /packages/1</code>

</details>

<details>
  <summary>10. What is DELETE used for?</summary>

<code>DELETE</code> is used to remove data.

Example:

<code>DELETE /packages/1</code>

</details>

<details>
  <summary>11. What is the relationship between CRUD and HTTP Methods?</summary>

* **Create** -> <code>POST</code>
* **Read** -> <code>GET</code>
* **Update** -> <code>PUT</code>
* **Delete** -> <code>DELETE</code>

</details>

<details>
  <summary>12. What is a Resource?</summary>

A resource is data represented by a URL.

Examples:

* <code>/packages</code> means all packages.
* <code>/packages/1</code> means the package with ID 1.

</details>

<details>
  <summary>13. What is the difference between <code>/packages</code> and <code>/packages/1</code>?</summary>

* <code>/packages</code> refers to a collection of data.
* <code>/packages/1</code> refers to a specific item.

</details>

<details>
  <summary>14. What is a Query Parameter?</summary>

Query Parameters are additional information included in a URL.

Examples:

* <code>/packages?page=2</code>
* <code>/packages?search=gold</code>

Common use cases:

* Search
* Filter
* Sort
* Pagination

</details>

<details>
  <summary>15. What is the difference between Path Parameters and Query Parameters?</summary>

* **Path:** <code>/packages/10</code> (refers to a specific resource)
* **Query:** <code>/packages?id=10</code> (used for filtering or passing additional parameters)

</details>

<details>
  <summary>16. What is a Request Body?</summary>

The request body is the part of the request that carries data from the client to the server.

Example:

```json
{
  "Name": "Gold Package",
  "Price": 25000000
}
```

</details>

<details>
  <summary>17. Why does POST usually have a Body?</summary>

Because <code>POST</code> is used to create data. The server needs to know what data should be created.

</details>

<details>
  <summary>18. Why does GET usually not use a Body?</summary>

Because <code>GET</code> is typically used only to retrieve data. No new data needs to be sent.

</details>

<details>
  <summary>19. What is <code>r.Body</code>?</summary>

<code>r.Body</code> is where Go stores the data sent by the client.

Example: JSON data sent from the client will be available in <code>r.Body</code>.

</details>

<details>
  <summary>20. Why is <code>r.Body</code> not a string?</summary>

Because Go does not know the format of the incoming data. It could be:

* JSON
* XML
* File / Image / Video

Therefore, Go provides <code>r.Body</code> as a **data stream** (raw stream of data).

</details>

<details>
  <summary>21. Why do we use <code>io.ReadAll(r.Body)</code>?</summary>

Because <code>r.Body</code> is still a raw data stream, so it must be read before it can be processed.

</details>

<details>
  <summary>22. What data type does <code>io.ReadAll(r.Body)</code> return?</summary>

It returns <code>[]byte</code> (a slice of bytes), **not** a <code>string</code>.

</details>

<details>
  <summary>23. What is a Struct?</summary>

A Struct is Go's way of grouping multiple related fields into a single object.

Example:

```go
type Package struct {
    Name        string
    Price       int
    Description string
}
```

</details>

<details>
  <summary>24. Why is JSON better than plain text?</summary>

Because JSON uses a <code>key -> value</code> structure.

Example:

```json
{
  "Name": "Gold Package",
  "Price": 25000000
}
```

With this format, the server can immediately determine that the value of <code>Name</code> is "Gold Package" and the value of <code>Price</code> is 25000000.

</details>

<details>
  <summary>25. What does <code>json.NewDecoder(r.Body).Decode(...)</code> do?</summary>

Its purpose is to convert JSON data (from the client) into a Go Struct.

Example:

```json
{"Name": "Gold Package"}
```

After decoding:

```go
Package{ Name: "Gold Package" }
```

</details>

<details>
  <summary>26. What is a Pointer?</summary>

A Pointer is the memory address of a variable. The <code>&</code> operator is used to retrieve that memory address.

</details>

<details>
  <summary>27. What is the difference between <code>pkg</code> and <code>&pkg</code>?</summary>

* <code>pkg</code> = the object's value/content.
* <code>&pkg</code> = the memory address where the object is stored.

</details>

<details>
  <summary>28. Why does Decode use <code>&pkg</code>?</summary>

Because the <code>Decode</code> function needs to modify the original object in memory. If you pass <code>Decode(pkg)</code>, the function only receives a copy of the value, so any changes will not affect the original object.

</details>

<details>
  <summary>29. What have we successfully built so far?</summary>

The API can currently:

* [x] HTTP Server
* [x] Routing
* [x] POST Request
* [x] Request Body
* [x] JSON Decode
* [x] Struct
* [x] Basic Pointer Usage
* [x] Response

**Next Steps:**

* [ ] Store data in a slice
* [ ] GET all packages
* [ ] GET package by ID
* [ ] PUT package
* [ ] DELETE package

**Advanced Topics Afterward:**

* JSON File Database
* Middleware
* Authentication & Authorization (JWT)
* Router & Framework (Gin/Fiber)
* SQL Database

</details>

<br/>

#### Statement

> modul pembelajaran ini dibuat oleh benaya joshua dari kamar320 <br/>
> **website**: [kamar320.com](https://www.kamar320.com/) <br/>
> **instagram**: [@inside.kamar320](https://www.instagram.com/inside.kamar320/) <br/>
> **email**: [information@kamar320.com](mailto:information@kamar320.com) <br/>
