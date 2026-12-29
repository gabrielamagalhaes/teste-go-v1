package service


// IMPLEMENTAR O TESTE FATAL - VER DEPOIS


import (
	"testing"
	"time"
	"api/internal/model"
)

	func TestValidateEvent(t *testing.T) {
		// Teste de caso válido
		event := model.Event{
			EventID:    "123e4567-e89b-12d3-a456-426614174000",
			DeveloperID: "dev123",
			Tool:        "bedrock",
			Quantity:    10.0,
			CostUSD:     100.0,
			Timestamp:   "2026-12-01T12:00:00Z",
		}

		errors := ValidateEvent(event)
		// len retorna o tamanho do slice errors. Se for diferente de 0, significa que houve erros de validação inesperados.
		// se for válido então len == 0, e não deve haver erros de validação.
		if len(errors) != 0 {
			t.Errorf("Esperado nenhum erro, mas recebeu: %d", len(errors))
		}
	}

	// testa uuid inválido
	func TestUUIDInvalido(t *testing.T) {
		event := model.Event{
			EventID:    "123",
			DeveloperID: "dev-123",
			Tool:        "bedrock",
			Quantity:    10.0,
			CostUSD:     100.0,
			Timestamp:   "2026-12-01T12:00:00Z",
		}

		errors := ValidateEvent(event)
		if len(errors) != 1 {
			t.Errorf("Esperado 1 erro, mas recebeu: %d", len(errors))
		}
	}

	//testa ferramenta invalida
	func TestFerramentaInvalida(t *testing.T) {
		event := model.Event{
			EventID:    "123e4567-e89b-12d3-a456-426614174000",	
			DeveloperID: "dev-123",
			Tool:        "invalid-tool",
			Quantity:    10.0,
			CostUSD:     100.0,
			Timestamp:   "2026-12-01T12:00:00Z",
		}

		errors := ValidateEvent(event)
		if len(errors) != 1 {
			t.Errorf("Esperado 1 erro, mas recebeu: %d", len(errors))
		}
	}

	//testa timestamp futuro
	func TestTimestampFuturo(t *testing.T) {
		event := model.Event{
			EventID:    "123e4567-e89b-12d3-a456-426614174000",
			DeveloperID: "dev-123",
			Tool:        "bedrock",
			Quantity:    10.0,
			CostUSD:     100.0,
			Timestamp:   time.Now().Add(time.Hour * 24).Format(time.RFC3339), // timestamp futuro
		}
		errors := ValidateEvent(event)
		if len(errors) != 1 {
			t.Errorf("Esperado 1 erro, mas recebeu: %d", len(errors))
		}
	}

	//testa múltiplos erros
	func TestMultiplosErros(t *testing.T) {
		event := model.Event{
			EventID:    "inválido",
			DeveloperID: "",
			Tool:        "invalid-tool",
			Quantity:    -10.0,
			CostUSD:     -100.0,
			Timestamp:   "invalid-timestamp",
		}
		errors := ValidateEvent(event)

		if len(errors) != 6 {
			t.Errorf("Esperado 6 erros, mas recebeu: %d", len(errors))
		}
	}

	// testa id_developer vazio. Aqui espera-se um erro pois o campo esta vazio
	func TestIDDeveloperVazio(t *testing.T) {
		event := model.Event{
			EventID:    "123e4567-e89b-12d3-a456-426614174000",
			DeveloperID: "",
			Tool:        "devin",
			Quantity:    12.5,
			CostUSD:     28.13,
			Timestamp:   "2026-12-15T10:30:00Z",
		}
		errors := ValidateEvent(event)

		if len(errors) != 1 {
			t.Errorf("Esperado 1 erro, mas recebeu: %d", len(errors))
		}
	}

	// testa o quantity menor ou igual a 0
	func TestQuantityMenorIgualZero(t *testing.T) {
		event := model.Event{
			EventID:    "123e4567-e89b-12d3-a456-426614174000",
			DeveloperID: "dev-123",
			Tool:        "devin",
			Quantity:    0,
			CostUSD:     28.13,
			Timestamp:   "2026-12-15T10:30:00Z",
		}
		errors := ValidateEvent(event)

		if len(errors) != 1 {
			t.Errorf("Esperado 1 erro, mas recebeu: %d", len(errors))
		}

		//negativo
		event.Quantity = -5
		errors = ValidateEvent(event)

		if len(errors) != 1 {
			t.Errorf("Quantidade negativa: esperado 1 erro, mas recebeu: %d", len(errors))
		}

	}

	// testa cost_usd negativo
	func TestCostUSDNegativo(t *testing.T) {
		event := model.Event{
			EventID:    "123e4567-e89b-12d3-a456-426614174000",
			DeveloperID: "dev-123",
			Tool:        "copilot",
			Quantity:    12.5,
			CostUSD:     -10,
			Timestamp:   "2026-12-15T10:30:00Z",
		}
		errors := ValidateEvent(event)

		if len(errors) != 1 {
			t.Errorf("Esperado 1 erro, mas recebeu: %d", len(errors))
		}
	}

	//aceita valor 0 - valor limite?
	func TestCostUSDAceitaZero(t *testing.T) {
		event := model.Event{
			EventID:    "123e4567-e89b-12d3-a456-426614174000",
			DeveloperID: "dev-123",
			Tool:        "copilot",
			Quantity:    12.5,
			CostUSD:     0,
			Timestamp:   "2026-12-15T10:30:00Z",
		}
		errors := ValidateEvent(event)

		if len(errors) != 0 {
			t.Errorf("Custo 0 deveria ser válido, mas retornou: %d erros", len(errors))
		}
	}


	// timestamp invalido
	func TestTimestampInvalido(t *testing.T) {
		event := model.Event{
			EventID:    "123e4567-e89b-12d3-a456-426614174000",
			DeveloperID: "dev-123",
			Tool:        "bedrock",
			Quantity:    100,
			CostUSD:     5.50,
			Timestamp:   "20/12/2026",
		}
		errors := ValidateEvent(event)

		if len(errors) != 1 {
			t.Errorf("Timestamp inválido deveria retornar 1 erro, mas não retornou nenhum: %d", len(errors))
		}
	}



	// TESTES DOS CALCULOS

	func TestCalculateSummary(t *testing.T) {
		// Cria uma lista de eventos de teste
		events := []model.Event{
			{
				Tool:		"bedrock",
				Quantity:	1500,
				CostUSD:	6,
				Timestamp:	"2026-12-01T12:00:00Z",
			},
			{	
				Tool:		"copilot",
				Quantity:	100,
				CostUSD:	4,
				Timestamp:	"2026-12-01T12:00:00Z",
			},
			{
				Tool:		"devin",
				Quantity:	5,
				CostUSD:	10,
				Timestamp:	"2026-12-01T12:00:00Z",
			},
		}

		summary := calculateSummary("dev-123", "2026-12", events)

		//verifica total de eventos
		if summary.TotalEvents != 3 {
			t.Errorf("Esperado 3 eventos, mas recebeu: %d", summary.TotalEvents)
		}

		//verifica custo total
		if summary.TotalCostUSD != 20 {
			t.Errorf("Esperado custo total de 30, mas recebeu: %.2f", summary.TotalCostUSD)
		}

		//verifica quantidade de devin
		if summary.ByTool["devin"].Quantity != 5 {
			t.Errorf("Quantidade Devin incorreta: %.2f", summary.ByTool["devin"].Quantity)
		}

		//testa qtd do copilot
		if summary.ByTool["copilot"].Quantity != 100 {
			t.Errorf("Esperado 25 requisições para copilot, mas recebeu: %.2f", summary.ByTool["copilot"].Quantity)
		}

		//testa qtd do bedrock
		if summary.ByTool["bedrock"].Quantity != 1500 {
			t.Errorf("Esperado 10 requisições para bedrock, mas recebeu: %.f2", summary.ByTool["bedrock"]. Quantity)
		}

		//verifica última atividade
		if summary.LastActivity != "2026-12-01T12:00:00Z" {
			t.Errorf("Esperado última atividade em 2026-12-01T12:00:00Z, mas recebeu: %s", summary.LastActivity)
		}
	}
	// TABLE DRIVEN TESTS

	// cria uma lista de testes, cada teste é representado por uma estrutura contendo o nome do teste, o evento a ser validado e o número esperado de erros de validação.
// 	tests := []struct {
// 		name  string
// 		event model.Event
// 		expectedErrors int
// 	}{
// 		{
// 			name: "Evento válido",
// 			event: validEvent,
// 			expectedErrors: 0,
// 		},
// 		{
// 			name: "UUID inválido",
// 			event: func() model.Event {
// 				e := validEvent
// 				e.EventID = "invalid-uuid"
// 				return e
// 			}(),
// 			expectedErrors: 1,
// 		},
// 		{
// 			name: "DeveloperID vazio",
// 			event: func() model.Event {
// 				e := validEvent
// 				e.DeveloperID = ""
// 				return e
// 			}(),
// 			expectedErrors: 1,
// 		},
// 		{
// 			name: "Quantidade inválida",
// 			event: func() model.Event {
// 				e := validEvent
// 				e.Quantity = 0
// 				return e
// 			}(),
// 			expectedErrors: 1,
// 		},
// 		{
// 			name: "Custo negativo",
// 			event: func() model.Event {
// 				e := validEvent
// 				e.CostUSD = -10
// 				return e
// 			}(),
// 			expectedErrors: 1,
// 		},
// 		{
// 			name: "Timestamp inválido",
// 			event: func() model.Event {
// 				e := validEvent
// 				e.Timestamp = "invalid-timestamp"
// 				return e
// 			}(),
// 			expectedErrors: 1,
// 		},
// 		{
// 			name: "Timestamp futuro",
// 			event: func() model.Event {
// 				e := validEvent
// 				e.Timestamp = time.Now().Add(time.Hour * 24).Format(time.RFC3339)
// 				return e
// 			}(),
// 			expectedErrors: 1,
// 		},
// 		{
// 			name: "Múltiplos erros",
// 			event: model.Event {
// 				EventID: "invalido",
// 				DeveloperID: "",
// 				Tool: "chatgpt",
// 				Quantity: -5,
// 				CostUSD: -10,
// 				Timestamp: "data-timestamp",
// 			},
// 			expectedErrors: 6,
// 		},
// 	}

// 	for _, tt := range tests {
// 		// tt executa cada teste individualmente, usando o nome do teste para identificar qual caso está sendo executado. Isso ajuda a localizar rapidamente falhas específicas durante a execução dos testes.
// 		t.Run(tt.name, func(t *testing.T) {
// 			errors := ValidateEvent(tt.event)
// 			if len(errors) != tt.expectedErrors {
// 				t.Errorf(
// 					"Esperado %d erros, mas recebeu: %d", tt.expectedErrors, len(errors)
// 				)
// 			}
// 		})
// 	}
// }
