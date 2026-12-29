package service 

import (
	"strings"
	"time"
	"math"

	// rodar go get github.com/google/uuid
	"github.com/google/uuid"

	"api/internal/model"
)

// o append permite retornar todos os erros de validação encontrados, em vez de parar na primeira falha. Isso é útil para fornecer feedback completo ao usuário ou desenvolvedor sobre todos os problemas encontrados no evento.

type ValidarError struct {
	Field   string `json: "field"`
	Message string `json: "message"`
}

// event model.Event = representa o evento de consumo que será validado
func ValidateEvent(event model.Event) []ValidarError {
	//[]ValidarError = representa uma lista de erros de validação que podem ocorrer durante a validação do evento. Cada erro é representado por uma estrutura ValidarError, que contém o nome do campo que falhou na validação e uma mensagem descrevendo o erro.
	var errors []ValidarError

	// valida uuid
	if _, err := uuid.Parse(event.EventID); err != nil {
		errors = append(errors, ValidarError{
			Field:   "event_id",
			Message: "UUID do evento inválido",
		})
	}
	// return errors


	//validação do developer_id
	if strings.TrimSpace(event.DeveloperID) == "" {
		errors = append(errors, ValidarError{
			Field:   "developer_id",
			Message: "ID do desenvolvedor não pode ser vazio",
		})
	}

	// validação da ferramenta
	if event.Tool != "bedrock" &&
		event.Tool != "copilot" &&
		event.Tool != "devin" {

		errors = append(errors, ValidarError{
			Field:   "tool",
			Message: "Ferramenta inválida. Deve ser 'bedrock', 'copilot' ou 'devin'",
		})
	}

	// validação da quantidade
	// if event.Quantity <= 0 {
	if math.IsNaN(event.Quantity) || 
		math.IsInf(event.Quantity, 0) || 
		event.Quantity <= 0 {	

		errors = append(errors, ValidarError{
			Field:   "quantity",
			Message: "A quantidade deve ser um valor maior que 0",
		})
	}

	// validação do custo
	// if event.CostUSD < 0 {
	// usando o math abaixo para lidar com casos de NaN (Not a Number) e infinitos, que podem ocorrer em operações matemáticas. Se o custo for NaN ou infinito, ele será considerado inválido.
	if math.IsNaN(event.CostUSD) || 
		math.IsInf(event.CostUSD, 0) || 
		event.CostUSD < 0 {
		
		errors = append(errors, ValidarError{
			Field:   "cost_usd",
			Message: "O custo não pode ser negativo",
		})
	}

	// validação do timestamp		
	timestamp, err := time.Parse(time.RFC3339, event.Timestamp)

	if err != nil {
		errors = append(errors, ValidarError{
			Field:   "timestamp",
			Message: "Timestamp inválido. Deve estar no formato ISO-8601",
		})
	} else if timestamp.After(time.Now()) {
		errors = append(errors, ValidarError{
			Field:   "timestamp",
			Message: "Timestamp inválido. Não pode ser uma data futura",
		})
	}

	return errors
}

// paramentros da função: devID, month e events que recebem valores do tipo string, string e slice de model.
// Event, respectivamente. A função retorna um valor do tipo model.Summary, 
// que representa o resumo do consumo por desenvolvedor.
// e retorna model.Summary, que representa o resumo do consumo por desenvolvedor.
func calculateSummary(
	developerID string,
	month string,
	events []model.Event,
) model.Summary {
	
	//cria a var summary, que começam com valores padrão. 
	// O campo ByTool é inicializado como um mapa vazio, que será preenchido posteriormente com os resumos por ferramenta.
	summary := model.Summary{
		DeveloperID: developerID,
		Month:       month,
		ByTool:      make(map[string]model.ToolSummary),
	}	
	
	for _, event := range events {

		// contra o evento - incremeta o valor ex: evento = evento + 1
		summary.TotalEvents++

		//soma custo total . o += soma um novalor ao valo já existente. Ex: total = total + event.CostUSD
		summary.TotalCostUSD += event.CostUSD

		//recupera totais da ferramenta
		tool := summary.ByTool[event.Tool]

		// atualiza totais da ferramenta
		tool.Quantity += event.Quantity
		tool.CostUSD += event.CostUSD
		tool.Events++

		//salva os totais atualizados da ferramenta no resumo
		summary.ByTool[event.Tool] = tool

		// identifica a última atividade
		// if event.Timestamp > summary.LastActivity {
		// 	summary.LastActivity = event.Timestamp
		// }

		//substituir por:
		dataEvento, _ := time.Parse(time.RFC3339, event.Timestamp)
		dataUltimaAtividade, _ := time.Parse(time.RFC3339, summary.LastActivity)	

		if summary.LastActivity == "" || dataEvento.After(dataUltimaAtividade) {
			summary.LastActivity = event.Timestamp
		}
	}
	return summary
}