function getExercutions(trainingId, exerciseId) {
    console.log("execucoes")
    console.log(trainingId)
    console.log(exerciseId)

    var exercisesDiv = document.getElementById("exercises_div");
    exercisesDiv.style = "display: none";
    var executionsDiv = document.getElementById("executions_div");
    executionsDiv.style = "display: block";
    removeChildren("executions");

    var exercise = document.getElementById("exerciseId");
    exercise.innerHTML = "Exercicio <b>" + exerciseId + "</b>";


    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        console.log("execucoes response");
        console.log(this.readyState);
        console.log(this.status);
        console.log(this.responseText);
        if (this.readyState == 4) {
            if (this.status == 200) {
                var response = JSON.parse(this.responseText)
                console.log(response)
                response.executions.forEach(function(execution) {
                    addExecution(execution);
                });
            } else {
                alert("Erro " + this.status + " " + this.responseText)
            }
        }

    }

    url = "https://5ykprrxx6a.execute-api.sa-east-1.amazonaws.com/prod/nadademais-executions?exerciseId=" + exerciseId
    xhttp.open("GET", url);
    xhttp.send();
}

function addExecution(execution) {
    const row = document.createElement("div");
    row.classList.add("row");
    const button = document.createElement("button");
    button.classList.add("btn");
    button.classList.add("btn-primary");
    button.classList.add("btn-block");
    button.innerHTML = execution.ExecutionDate
    row.appendChild(button);
    var trainings = document.getElementById("exercises");
    exercises.appendChild(row);

    var separator = document.createElement("div");
    separator.classList.add("row");
    var hr = document.createElement("hr");
    row.appendChild(hr);
    exercises.appendChild(separator);
}
