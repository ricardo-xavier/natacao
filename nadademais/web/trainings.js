function getTrainings() {
    console.log("treinos")

    var trainingsDiv = document.getElementById("trainings_div");
    trainingsDiv.style = "display: block; margin: 25px 25px";
    removeChildren("trainings");

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        console.log("treinos response");
        console.log(this.readyState);
        console.log(this.status);
        console.log(this.responseText);
        if (this.readyState == 4) {
            if (this.status == 200) {
                var response = JSON.parse(this.responseText)
                var body = JSON.parse(response.body)
                body.trainings.forEach(function(training) {
                    addTraining(training);
                });
            } else {
                alert("Erro " + this.status + " " + this.responseText)
            }
        }

    }

    url = "https://5ykprrxx6a.execute-api.sa-east-1.amazonaws.com/prod/nadademais-trainings"
    xhttp.open("GET", url);
    xhttp.send();
}

function addTraining(training) {
    const row = document.createElement("div");
    row.classList.add("row");
    const button = document.createElement("button");
    button.classList.add("btn");
    button.classList.add("btn-primary");
    button.classList.add("btn-block");
    button.innerHTML = training.trainingId;
    button.onclick = function() {
        getExercises(training.trainingId)
    };
    row.appendChild(button);
    var trainings = document.getElementById("trainings");
    trainings.appendChild(row);

    var separator = document.createElement("div");
    separator.classList.add("row");
    var hr = document.createElement("hr");
    row.appendChild(hr);
    trainings.appendChild(separator);
}

