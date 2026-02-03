let guesses = [];

async function startGame() {
  let res = await fetch("/start");
  let data = await res.json();

  updateUI(data);
  guesses = [];
  document.getElementById("history").innerHTML = "";
}

async function submitGuess() {
  let guess = parseInt(document.getElementById("guessInput").value);

  guesses.push(guess);

  let res = await fetch("/guess", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({guess: guess})
  });

  let data = await res.json();

  document.getElementById("message").innerText = data.message;

  // Update guess history
  let historyList = document.getElementById("history");
  let li = document.createElement("li");
  li.innerText = guess;
  historyList.appendChild(li);

  // Sounds
  if (data.result === "wrong") {
    document.getElementById("wrongSound").play();
  }

  if (data.result === "correct") {
    document.getElementById("correctSound").play();
    document.getElementById("history").innerHTML = "";
  }

  if (data.result === "gameover") {
    alert("Game Over! Restarting...");
    document.getElementById("history").innerHTML = "";
  }

  updateUI(data);

  // Finished game
  if (data.finished) {
    alert("🎉 You won the whole game!");
  }
}

function restartGame() {
  startGame();
}

function updateUI(data) {
  document.getElementById("level").innerText = data.level;
  document.getElementById("maxNumber").innerText = data.maxNumber;
  document.getElementById("guesses").innerText = data.guessesLeft;
  document.getElementById("score").innerText = data.score;
}

startGame();
