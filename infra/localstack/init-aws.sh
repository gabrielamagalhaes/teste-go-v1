#!/bin/bash

set -e

echo "Criando tabela no DynamoDB..."

awslocal dynamodb create-table \
    --table-name consumo_ia \
    --attribute-definitions \
        AttributeName=developer_id,AttributeType=S \
        AttributeName=event_key,AttributeType=S \
    --key-schema \
        AttributeName=developer_id,KeyType=HASH \
        AttributeName=event_key,KeyType=RANGE \
    --billing-mode PAY_PER_REQUEST

echo "Tabela criada com sucesso!"