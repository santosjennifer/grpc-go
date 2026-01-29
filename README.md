# GetUser – gRPC em Go

Este projeto implementa um **serviço gRPC em Go** que consulta a **API pública do GitHub** para retornar informações de um usuário a partir do `username`.

O fluxo é:

```
Client (gRPC) → Server (gRPC) → GitHub API → Server → Client
```

---

## 📁 Estrutura do projeto

```
getuser/
├── go.mod
├── proto/
│   └── user.proto
│   └── gen/
│       ├── user.pb.go
│       └── user_grpc.pb.go
├── server/
│   ├── main.go
│   └── internal/
│       └── user.go
└── client/
    └── main.go
```

---

## 1️⃣ Pré-requisitos

* Go **1.25**
* `protoc` (Protocol Buffers Compiler)
* Plugins Go para protobuf e gRPC

---

## 2️⃣ Instalar o `protoc`

### Windows (Chocolatey)

```powershell
choco install protoc
```

---

## 3️⃣ Instalar plugins Go

```powershell
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

⚠️ Garanta que o diretório abaixo esteja no **PATH**:

```
C:\Users\SEU_USUARIO\go\bin
```

Verifique:

```powershell
protoc-gen-go --version
protoc-gen-go-grpc --version
```

---

## 4️⃣ Gerar código Go a partir do `.proto`

Na raiz do projeto:

```powershell
protoc --go_out=. --go-grpc_out=. proto/user.proto
```

Arquivos gerados:

```
proto/gen/user.pb.go
proto/gen/user_grpc.pb.go
```

⚠️ **Nunca edite esses arquivos manualmente**.

---

## 5️⃣ Rodar o servidor gRPC

```powershell
go run server/main.go
```

Saída esperada:

```text
Listening on Port: 8300!
```

O servidor:

* expõe o método `GetUser`
* chama a API do GitHub
* converte JSON → protobuf

---

## 6️⃣ Rodar o client gRPC

Em outro terminal:

```powershell
go run client/main.go
```

Informe um username do GitHub:

```text
Enter the UserName: torvalds
```

Exemplo de resposta:

```text
Response from server: id:1024025 name:"Linus Torvalds" username:"torvalds" ...
```
