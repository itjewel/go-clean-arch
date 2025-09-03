go run cmd/main.go
POST http://localhost:8080/users
Content-Type: application/json

{
  "id": 1,
  "name": "Alice",
  "age": 25
}


#GET http://localhost:8080/users
[
  {
    "id": 1,
    "name": "Alice",
    "age": 25
  }
]


#POST http://localhost:8080/products
Content-Type: application/json

{
  "id": 101,
  "name": "Laptop",
  "price": 1200
}

#GET http://localhost:8080/products
[
  {
    "id": 101,
    "name": "Laptop",
    "price": 1200
  }
]
