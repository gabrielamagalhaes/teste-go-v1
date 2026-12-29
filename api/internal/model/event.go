package model

// Event: representa o evento de consumo
type Event struct {
	// aqui os nomes começam com letra maiúscula para que sejam exportados e possam ser acessados 
	// de outros pacotes. Como o handler ou service por exemplo. Se fossem minúsculas, seriam privadas e não poderiam ser acessadas fora do pacote model.
	EventID		string	`json:"event_id" dynamodbav:"event_id"`
	DeveloperID	string	`json:"developer_id" dynamodbav:"developer_id"`
	Tool		string	`json:"tool" dynamodbav:"tool"` 
	Quantity	float64	`json:"quantity" dynamodbav:"quantity"`
	CostUSD		float64	`json:"cost_usd" dynamodbav:"cost_usd"`
	Timestamp	string	`json:"timestamp" dynamodbav:"timestamp"`
}

// ToolSummary: resresenta o resumo do consumo por ferramenta
type ToolSummary struct {
	Quantity	float64	`json:"quantity"`
	CostUSD 	float64	`json:"cost_usd"`
	Events		int	`json:"events"`
}

// Summary:	representa o resumo do consumo por desenvolvedor
type Summary struct {
	DeveloperID		string	`json:"developer_id"`
	Month			string	`json:"month"`
	TotalCostUSD	float64	`json:"total_cost_usd"`
	TotalEvents		int	`json:"total_events"`
	// no map, a chave é uma string com o nome da ia utilizada 
	// e o valor é um ToolSummary, que contém o resumo do consumo daquela ferramenta específica.
	ByTool			map[string]ToolSummary	`json:"by_tool"`
	LastActivity	string	`json:"last_activity"`
}