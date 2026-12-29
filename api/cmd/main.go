package main 

import (
// 	"fmt"
// 	"os"
	// a biblioteca log exibe mensagens e erros
	"log"
	"net/http"
)

func main() {
	// identifica qual função executar quando uma requisição é recebida.
	mux := http.NewServeMux()

	// registra um endpoint para a rota /health, que retorna um status de saúde da API. Que vai responder
	// com 200 OK e uma mensagem de sucesso.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("API funfionando correctamente!"))
	})

	log.Println("Servidor iniciado na porta 8080. Acesse: http://localhost:8080/health para verificar o status de saúde da API.")

	// inicializa o servidor HTTP na porta 8080 e registra o mux como o manipulador de requisições. 
	// Se houver algum erro ao iniciar o servidor, ele será registrado e o programa será encerrado.
	log.Fatal(http.ListenAndServe(":8080", mux))
}