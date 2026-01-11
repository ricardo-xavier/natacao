function getExercises(trainingId) {
    console.log("exercicios")
    console.log(trainingId)

    var trainingsDiv = document.getElementById("trainings_div");
    trainingsDiv.style = "display: none";
    var exercisesDiv = document.getElementById("exercises_div");
    exercisesDiv.style = "display: block";
    removeChildren("exercises");

    var training = document.getElementById("trainingId");
    training.innerHTML = "Treino <b>" + trainingId + "</b>";


    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        console.log("exercicios response");
        console.log(this.readyState);
        console.log(this.status);
        console.log(this.responseText);
        if (this.readyState == 4) {
            if (this.status == 200) {
                var response = JSON.parse(this.responseText)
                console.log(response)
                response.exercises.forEach(function(exercise) {
                    addExercise(exercise);
                });
            } else {
                alert("Erro " + this.status + " " + this.responseText)
            }
        }

    }

    url = "https://5ykprrxx6a.execute-api.sa-east-1.amazonaws.com/prod/nadademais-exercises?trainingId=" + trainingId
    xhttp.open("GET", url);
    xhttp.send();
}

function addExercise(exercise) {
    const row = document.createElement("div");
    row.classList.add("row");
    const button = document.createElement("button");
    button.classList.add("btn");
    button.classList.add("btn-primary");
    button.classList.add("btn-block");
    button.innerHTML = exercise.exerciseId;
    if (exercise.series) {
        button.innerHTML = button.innerHTML + " " + exercise.series + "x"
        if (exercise.interval) {
            button.innerHTML = button.innerHTML + " i" + exercise.interval
        }
    }
    button.onclick = function() {
        console.log(exercise.exerciseId)
    };
    row.appendChild(button);
    var trainings = document.getElementById("exercises");
    exercises.appendChild(row);

    var separator = document.createElement("div");
    separator.classList.add("row");
    var hr = document.createElement("hr");
    row.appendChild(hr);
    exercises.appendChild(separator);
}

function backToTrainings() {
    var exercisesDiv = document.getElementById("exercises_div");
    exercisesDiv.style = "display: none";
    getTrainings();
}

