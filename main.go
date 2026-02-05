package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	_ "modernc.org/sqlite" // Importa o driver SQLite pure Go
)

// Estruturas para mapear o JSON
type Column string

type Table struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
}

type Schema struct {
	Tables []Table `json:"tables"`
}

func main() {
	f, _ := os.OpenFile("log_erros.txt", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	defer f.Close()
	log.SetOutput(f) // Agora tudo que for log.Println vai para o arquivo, não para o console

	// 1. Abrir/Criar o banco de dados
	db, err := sql.Open("sqlite", "meubanco.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 2. Ler o arquivo JSON
	jsonData, err := os.ReadFile("schema.json")
	if err != nil {
		log.Fatalf("Erro ao ler schema.json: %v", err)
	}

	var schema Schema
	if err := json.Unmarshal(jsonData, &schema); err != nil {
		log.Fatalf("Erro ao parsear JSON: %v", err)
	}

	// 3. Iterar sobre as tabelas e criá-las
	for _, table := range schema.Tables {
		// Monta a query: CREATE TABLE IF NOT EXISTS nome (coluna1, coluna2, ...)
		columnsJoined := strings.Join(table.Columns, ", ")
		query := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s);", table.Name, columnsJoined)

		fmt.Printf("Criando tabela: %s...\n", table.Name)
		_, err := db.Exec(query)
		if err != nil {
			log.Fatalf("Erro ao criar tabela %s: %v", table.Name, err)
		}
	}

	fmt.Println("Banco de dados sincronizado com sucesso!")
}
