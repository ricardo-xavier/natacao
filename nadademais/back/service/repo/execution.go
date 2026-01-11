package repo

import (
	"context"
	"nadademais/model"
	"github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
)

func GetExecutions(client *dynamodb.Client, athleteId string, exerciseId string) []model.Execution {
    var executions []model.Execution
	key := expression.Key("hash").Equal(expression.Value(athleteId + "#" + exerciseId))
	expr, err := expression.NewBuilder().WithKeyCondition(key).Build()
	if err != nil {
        panic(err)
	}

	queryPaginator := dynamodb.NewQueryPaginator(client, &dynamodb.QueryInput{
		TableName:                 aws.String("NADADEMAIS"),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		KeyConditionExpression:    expr.KeyCondition(),
	})

	for queryPaginator.HasMorePages() {
		response, err := queryPaginator.NextPage(context.TODO())
	    if err != nil {
            panic(err)
	    }
		var executionsPage []model.Execution
		err = attributevalue.UnmarshalListOfMaps(response.Items, &executionsPage)
	    if err != nil {
            panic(err)
	    }
		executions = append(executions, executionsPage...)
	}

	return executions
}
