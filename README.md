# Go SQLite Schema Automator

Este projeto é um utilitário em Go que lê a estrutura de um banco de dados a partir de um arquivo JSON e cria automaticamente as tabelas em um banco SQLite. 

A principal vantagem é o uso do driver `modernc.org/sqlite`, que é escrito em Go puro (sem CGO), permitindo compilação cruzada fácil e binários estáticos independentes.

## 🚀 Tecnologias Utilizadas

* **Linguagem:** Go 1.21+
* **Banco de Dados:** SQLite
* **Driver:** `modernc.org/sqlite` (Pure Go)

## 📁 Estrutura do Arquivo JSON (`schema.json`)

O arquivo de configuração deve seguir o formato abaixo para que as tabelas sejam criadas corretamente:

```json
{
  "tables": [
    {
      "name": "nome_da_tabela",
      "columns": [
        "id INTEGER PRIMARY KEY AUTOINCREMENT",
        "coluna_texto TEXT NOT NULL",
        "coluna_valor REAL"
      ]
    }
  ]
}

```

## 🛠️ Como Instalar e Rodar

1. Inicie o módulo Go:
```bash
go mod init meu-projeto-sqlite

```


2. Baixe as dependências:
```bash
go get modernc.org/sqlite
go mod tidy

```


3. Execute o código:
```bash
go run main.go

```



## 📦 Compilação para Distribuição (Windows)

Para gerar um executável otimizado para Windows, sem janela de console (ideal para apps em background ou GUI) e com tamanho reduzido:

```powershell
$env:GOOS="windows"; $env:GOARCH="amd64"; go build -ldflags="-s -w -H windowsgui" -o app.exe

```

### Explicação das Flags:

* `-s -w`: Remove tabelas de símbolos e informações de debug (reduz o tamanho do arquivo).
* `-H windowsgui`: Impede que o prompt de comando (janela preta) abra ao executar o programa.
* `$env:GOOS="windows"`: Define o sistema operacional alvo como Windows.

## ⚖️ Performance: Python vs Go

Este projeto optou por Go devido a:

1. **Binário Único:** Não exige instalação de interpretador no cliente.
2. **Velocidade:** Processamento de dados e concorrência superiores ao Python.
3. **Portabilidade:** Compilação cruzada simplificada sem dependência de bibliotecas C externas.

---