# Exemplos de Uso - User API

Este documento contém exemplos práticos de uso da API.

## Índice

1. [Usando cURL](#usando-curl)
2. [Usando PowerShell](#usando-powershell)
3. [Usando JavaScript/Fetch](#usando-javascriptfetch)
4. [Usando Python](#usando-python)
5. [Usando Postman](#usando-postman)

---

## Usando cURL

### 1. Health Check

```bash
curl http://localhost:8080/health
```

**Resposta:**
```json
{"status":"ok"}
```

### 2. Criar Usuário

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "João Silva",
    "email": "joao@example.com"
  }'
```

**Resposta (201 Created):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "João Silva",
  "email": "joao@example.com",
  "created_at": "2025-10-17T10:30:00Z",
  "updated_at": "2025-10-17T10:30:00Z"
}
```

### 3. Listar Todos os Usuários

```bash
curl http://localhost:8080/api/v1/users
```

**Resposta (200 OK):**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "João Silva",
    "email": "joao@example.com",
    "created_at": "2025-10-17T10:30:00Z",
    "updated_at": "2025-10-17T10:30:00Z"
  }
]
```

### 4. Buscar Usuário por ID

```bash
# Substitua {id} pelo ID real do usuário
curl http://localhost:8080/api/v1/users/550e8400-e29b-41d4-a716-446655440000
```

### 5. Atualizar Usuário

```bash
curl -X PUT http://localhost:8080/api/v1/users/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "João Pedro Silva",
    "email": "joaopedro@example.com"
  }'
```

### 6. Deletar Usuário

```bash
curl -X DELETE http://localhost:8080/api/v1/users/550e8400-e29b-41d4-a716-446655440000
```

**Resposta (204 No Content):**
(Sem corpo de resposta)

---

## Usando PowerShell

### 1. Health Check

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/health" -Method Get
```

### 2. Criar Usuário

```powershell
$body = @{
    name = "Maria Santos"
    email = "maria@example.com"
} | ConvertTo-Json

$response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users" `
    -Method Post `
    -ContentType "application/json" `
    -Body $body

$response
```

### 3. Listar Todos os Usuários

```powershell
$users = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users" -Method Get
$users | Format-Table
```

### 4. Buscar Usuário por ID

```powershell
$userId = "550e8400-e29b-41d4-a716-446655440000"
$user = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users/$userId" -Method Get
$user
```

### 5. Atualizar Usuário

```powershell
$userId = "550e8400-e29b-41d4-a716-446655440000"
$body = @{
    name = "Maria Santos Silva"
    email = "maria.silva@example.com"
} | ConvertTo-Json

$response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users/$userId" `
    -Method Put `
    -ContentType "application/json" `
    -Body $body

$response
```

### 6. Deletar Usuário

```powershell
$userId = "550e8400-e29b-41d4-a716-446655440000"
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users/$userId" -Method Delete
```

### Script Completo de Teste

```powershell
# Script de teste completo
Write-Host "=== Testando User API ===" -ForegroundColor Cyan

# 1. Health Check
Write-Host "`n1. Health Check..." -ForegroundColor Yellow
$health = Invoke-RestMethod -Uri "http://localhost:8080/health"
Write-Host "Status: $($health.status)" -ForegroundColor Green

# 2. Criar usuário
Write-Host "`n2. Criando usuário..." -ForegroundColor Yellow
$createBody = @{
    name = "Teste User"
    email = "teste@example.com"
} | ConvertTo-Json

$newUser = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users" `
    -Method Post -ContentType "application/json" -Body $createBody
Write-Host "Usuário criado: $($newUser.name) ($($newUser.id))" -ForegroundColor Green

# 3. Buscar usuário
Write-Host "`n3. Buscando usuário..." -ForegroundColor Yellow
$user = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users/$($newUser.id)"
Write-Host "Usuário encontrado: $($user.name)" -ForegroundColor Green

# 4. Atualizar usuário
Write-Host "`n4. Atualizando usuário..." -ForegroundColor Yellow
$updateBody = @{
    name = "Teste User Atualizado"
    email = "teste.atualizado@example.com"
} | ConvertTo-Json

$updated = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users/$($newUser.id)" `
    -Method Put -ContentType "application/json" -Body $updateBody
Write-Host "Usuário atualizado: $($updated.name)" -ForegroundColor Green

# 5. Listar todos
Write-Host "`n5. Listando todos os usuários..." -ForegroundColor Yellow
$users = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users"
Write-Host "Total de usuários: $($users.Count)" -ForegroundColor Green

# 6. Deletar usuário
Write-Host "`n6. Deletando usuário..." -ForegroundColor Yellow
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users/$($newUser.id)" -Method Delete
Write-Host "Usuário deletado com sucesso" -ForegroundColor Green

Write-Host "`n=== Testes concluídos ===" -ForegroundColor Cyan
```

---

## Usando JavaScript/Fetch

### HTML + JavaScript Completo

```html
<!DOCTYPE html>
<html lang="pt-BR">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>User API - Client</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        .response { background: #f4f4f4; padding: 10px; margin: 10px 0; border-radius: 5px; }
        button { margin: 5px; padding: 10px; cursor: pointer; }
        input { margin: 5px; padding: 8px; width: 300px; }
    </style>
</head>
<body>
    <h1>User API - Client</h1>

    <h2>Criar Usuário</h2>
    <input type="text" id="name" placeholder="Nome">
    <input type="email" id="email" placeholder="Email">
    <button onclick="createUser()">Criar</button>

    <h2>Listar Usuários</h2>
    <button onclick="listUsers()">Listar Todos</button>

    <h2>Resposta</h2>
    <div class="response" id="response"></div>

    <script>
        const API_URL = 'http://localhost:8080/api/v1';

        async function createUser() {
            const name = document.getElementById('name').value;
            const email = document.getElementById('email').value;

            try {
                const response = await fetch(`${API_URL}/users`, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                    },
                    body: JSON.stringify({ name, email }),
                });

                const data = await response.json();
                displayResponse(data);
            } catch (error) {
                displayResponse({ error: error.message });
            }
        }

        async function listUsers() {
            try {
                const response = await fetch(`${API_URL}/users`);
                const data = await response.json();
                displayResponse(data);
            } catch (error) {
                displayResponse({ error: error.message });
            }
        }

        function displayResponse(data) {
            document.getElementById('response').textContent = JSON.stringify(data, null, 2);
        }
    </script>
</body>
</html>
```

### Apenas JavaScript (Node.js)

```javascript
// user-api-client.js
const API_URL = 'http://localhost:8080/api/v1';

// Criar usuário
async function createUser(name, email) {
    const response = await fetch(`${API_URL}/users`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name, email }),
    });
    return response.json();
}

// Listar usuários
async function listUsers() {
    const response = await fetch(`${API_URL}/users`);
    return response.json();
}

// Buscar usuário
async function getUser(id) {
    const response = await fetch(`${API_URL}/users/${id}`);
    return response.json();
}

// Atualizar usuário
async function updateUser(id, name, email) {
    const response = await fetch(`${API_URL}/users/${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name, email }),
    });
    return response.json();
}

// Deletar usuário
async function deleteUser(id) {
    const response = await fetch(`${API_URL}/users/${id}`, {
        method: 'DELETE',
    });
    return response.status === 204;
}

// Exemplo de uso
(async () => {
    // Criar
    const user = await createUser('Carlos', 'carlos@example.com');
    console.log('Criado:', user);

    // Listar
    const users = await listUsers();
    console.log('Usuários:', users);

    // Atualizar
    const updated = await updateUser(user.id, 'Carlos Silva', 'carlos.silva@example.com');
    console.log('Atualizado:', updated);

    // Deletar
    await deleteUser(user.id);
    console.log('Deletado com sucesso');
})();
```

---

## Usando Python

### Script Completo

```python
#!/usr/bin/env python3
import requests
import json

API_URL = "http://localhost:8080/api/v1"

class UserAPIClient:
    def __init__(self, base_url=API_URL):
        self.base_url = base_url

    def create_user(self, name, email):
        """Cria um novo usuário"""
        response = requests.post(
            f"{self.base_url}/users",
            json={"name": name, "email": email}
        )
        response.raise_for_status()
        return response.json()

    def list_users(self):
        """Lista todos os usuários"""
        response = requests.get(f"{self.base_url}/users")
        response.raise_for_status()
        return response.json()

    def get_user(self, user_id):
        """Busca um usuário por ID"""
        response = requests.get(f"{self.base_url}/users/{user_id}")
        response.raise_for_status()
        return response.json()

    def update_user(self, user_id, name, email):
        """Atualiza um usuário"""
        response = requests.put(
            f"{self.base_url}/users/{user_id}",
            json={"name": name, "email": email}
        )
        response.raise_for_status()
        return response.json()

    def delete_user(self, user_id):
        """Deleta um usuário"""
        response = requests.delete(f"{self.base_url}/users/{user_id}")
        response.raise_for_status()
        return response.status_code == 204

    def health_check(self):
        """Verifica o status da API"""
        response = requests.get(f"{self.base_url.replace('/api/v1', '')}/health")
        response.raise_for_status()
        return response.json()


def main():
    """Exemplo de uso"""
    client = UserAPIClient()

    print("=== Testando User API ===\n")

    # Health check
    print("1. Health Check...")
    health = client.health_check()
    print(f"   Status: {health['status']}\n")

    # Criar usuário
    print("2. Criando usuário...")
    user = client.create_user("Ana Costa", "ana@example.com")
    print(f"   Criado: {user['name']} (ID: {user['id']})\n")

    # Buscar usuário
    print("3. Buscando usuário...")
    found = client.get_user(user['id'])
    print(f"   Encontrado: {found['name']}\n")

    # Listar usuários
    print("4. Listando todos os usuários...")
    users = client.list_users()
    print(f"   Total: {len(users)} usuário(s)\n")

    # Atualizar usuário
    print("5. Atualizando usuário...")
    updated = client.update_user(user['id'], "Ana Paula Costa", "anapaula@example.com")
    print(f"   Atualizado: {updated['name']}\n")

    # Deletar usuário
    print("6. Deletando usuário...")
    deleted = client.delete_user(user['id'])
    print(f"   Deletado: {deleted}\n")

    print("=== Testes concluídos ===")


if __name__ == "__main__":
    main()
```

### Instalação de Dependências

```bash
pip install requests
```

---

## Usando Postman

### Importar Collection

Crie um arquivo `user-api.postman_collection.json`:

```json
{
  "info": {
    "name": "User API",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Health Check",
      "request": {
        "method": "GET",
        "header": [],
        "url": {
          "raw": "http://localhost:8080/health",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["health"]
        }
      }
    },
    {
      "name": "Create User",
      "request": {
        "method": "POST",
        "header": [
          {
            "key": "Content-Type",
            "value": "application/json"
          }
        ],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"name\": \"John Doe\",\n  \"email\": \"john@example.com\"\n}"
        },
        "url": {
          "raw": "http://localhost:8080/api/v1/users",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["api", "v1", "users"]
        }
      }
    },
    {
      "name": "List Users",
      "request": {
        "method": "GET",
        "header": [],
        "url": {
          "raw": "http://localhost:8080/api/v1/users",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["api", "v1", "users"]
        }
      }
    },
    {
      "name": "Get User",
      "request": {
        "method": "GET",
        "header": [],
        "url": {
          "raw": "http://localhost:8080/api/v1/users/:id",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["api", "v1", "users", ":id"],
          "variable": [
            {
              "key": "id",
              "value": ""
            }
          ]
        }
      }
    },
    {
      "name": "Update User",
      "request": {
        "method": "PUT",
        "header": [
          {
            "key": "Content-Type",
            "value": "application/json"
          }
        ],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"name\": \"Jane Doe\",\n  \"email\": \"jane@example.com\"\n}"
        },
        "url": {
          "raw": "http://localhost:8080/api/v1/users/:id",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["api", "v1", "users", ":id"],
          "variable": [
            {
              "key": "id",
              "value": ""
            }
          ]
        }
      }
    },
    {
      "name": "Delete User",
      "request": {
        "method": "DELETE",
        "header": [],
        "url": {
          "raw": "http://localhost:8080/api/v1/users/:id",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["api", "v1", "users", ":id"],
          "variable": [
            {
              "key": "id",
              "value": ""
            }
          ]
        }
      }
    }
  ]
}
```

### Importar no Postman

1. Abra o Postman
2. Clique em "Import"
3. Selecione o arquivo `user-api.postman_collection.json`
4. Execute as requisições!

---

## Tratamento de Erros

### Exemplo de Erro - Email Inválido

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","email":"invalid-email"}'
```

**Response (400 Bad Request):**
```json
{
  "error": "failed to create user: invalid email format"
}
```

### Exemplo de Erro - Usuário Não Encontrado

**Request:**
```bash
curl http://localhost:8080/api/v1/users/non-existent-id
```

**Response (404 Not Found):**
```json
{
  "error": "failed to find user: user not found"
}
```

### Exemplo de Erro - Email Duplicado

**Response (400 Bad Request):**
```json
{
  "error": "email already exists"
}
```
