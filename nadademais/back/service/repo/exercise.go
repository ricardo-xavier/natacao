package repo

import (
	"context"
	"nadademais/model"
	"github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
)

func GetExercises(client *dynamodb.Client, athleteId string, trainingId string) []model.Exercise {
    var exercises []model.Exercise
	key := expression.Key("hash").Equal(expression.Value(athleteId + "#" + trainingId))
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
		var exercisesPage []model.Exercise
		err = attributevalue.UnmarshalListOfMaps(response.Items, &exercisesPage)
	    if err != nil {
            panic(err)
	    }
		exercises = append(exercises, exercisesPage...)
	}

	return exercises
}
