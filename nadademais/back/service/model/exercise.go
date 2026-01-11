package model

type Exercise struct {
    TrainingId string `dynamodbav:"hash" json:"trainingId"`
    ExerciseId string `dynamodbav:"sort" json:"exerciseId"`
    Order string `dynamodbav:"order" json:"order"`
    Series string `dynamodbav:"series" json:"series"`
    Interval string `dynamodbav:"interval" json:"interval"`
}

