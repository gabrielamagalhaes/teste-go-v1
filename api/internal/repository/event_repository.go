package repository

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"api/internal/model"
)

type EventRepository struct {
	db *dynamodb.Client
	tableName string
}

func NewEventRepository(db *dynamodb.Client, tableName string) *EventRepository {
	return &EventRepository{
		db:	db,
		tableName: tableName,
	}
}

func (r *EventRepository) SaveEvent(ctx context.Context, event model.Event) error {
	//normaliza o timestamp para UTC
	date, err :=time.Parse(time.RFC3339, event.Timestamp)
	if err != nil{
		return err
	}

	event.Timestamp = date.UTC().Format(time.RFC3339Nano)

	//converte o evento para o formato DynamoDB
	item, err := attributevalue.MarshalMap(event)
	if err != nil {
		return err
	}

	//cria a chave de ordenação
	eventKey := event.Timestamp + "#" + event.EventID

	item["event_key"] = &types.AttributeValueMemberS{
		Value: eventKey,
	}

	//grava no dynamodb
	_, err = r.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item: item,
		ConditionExpression: aws.String(
			"attribute_not_exists(developer_id) AND attribute_not_exists(event_key)",
		),
	})

	return err
}

// --parei qui
func (r *EventRepository) GetEvents(
	ctx context.Context,
	developerID string,
) ([]model.Event, error) {

	events := []model.Event{}

	paginator :=dynamodb.NewQueryPaginator(r.db, &dynamodb.QueryInput{
		TableName: aws.String(r.tableName),

		KeyConditionExpression: aws.String(
			"developer_id = id",
		),

		ExpressionAttributeValues: map[string]types.AttributeValue{
			":id": &types.AttributeValueMemberS{
				Value: developerID,
			},
		},
		ScanIndexForward: aws.Bool(false),
	})

	for paginator.HasMorePages() {
		
		result, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		var page []model.Event

		err = attributevalue.UnmarshalListOfMaps(
			result.Items,
			&page,
		)

		if err != nil {
			return nil, err
		}

		events = append(events, page...)
	}
	return events, nil
}

	