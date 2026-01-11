package repo

import (
	"context"
	"nadademais/model"
	"github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
)

func GetTrainings(client *dynamodb.Client, athleteId string) []model.Training {
    var trainings []model.Training
	key := expression.Key("hash").Equal(expression.Value(athleteId))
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
		var trainingsPage []model.Training
		err = attributevalue.UnmarshalListOfMaps(response.Items, &trainingsPage)
	    if err != nil {
            panic(err)
	    }
		trainings = append(trainings, trainingsPage...)
	}

	return trainings
}
