all: get_trainings get_trainings_main get_exercises get_exercises_main get_executions get_executions_main

clean:
	rm -f bootstrap get_trainings get_trainings_main get_exercises get_exercises_main get_executions get_executions_main

get_trainings: get_trainings.go repo/training.go model/training.go
	rm -f bootstrap
	go build -o get_trainings get_trainings.go
	cp get_trainings bootstrap
	zip ~/Documents/get_trainings.zip bootstrap

get_trainings_main: get_trainings_main.go repo/training.go model/training.go
	go build -o get_trainings_main get_trainings_main.go

get_exercises: get_exercises.go repo/exercise.go model/exercise.go
	rm -f bootstrap
	go build -o get_exercises get_exercises.go
	cp get_exercises bootstrap
	zip ~/Documents/get_exercises.zip bootstrap

get_exercises_main: get_exercises_main.go repo/exercise.go model/exercise.go
	go build -o get_exercises_main get_exercises_main.go

get_executions: get_executions.go repo/execution.go model/execution.go
	rm -f bootstrap
	go build -o get_executions get_executions.go
	cp get_executions bootstrap
	zip ~/Documents/get_executions.zip bootstrap

get_executions_main: get_executions_main.go repo/execution.go model/execution.go
	go build -o get_executions_main get_executions_main.go
