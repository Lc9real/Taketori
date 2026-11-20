const instruction = document.getElementById("instruction");
const numberDisplay = document.getElementById("number");
const startButton = document.getElementById("start-button");
const doneButton = document.getElementById("done-button");
const recallForm = document.getElementById("recall-form");
const recallLabel = document.getElementById("recall-label");
const answerInput = document.getElementById("answer");
const status = document.getElementById("status");

let sessionId;
let numbers = [];
let answers = [];
let learningTimes = [];
let recallTimes = [];

let learningStartedAt;
let recallStartedAt;
let currentNumber = 0;
let recallStep = 1;


async function startExperiment() {
    startButton.disabled = true;
    instruction.textContent = "Preparing experiment...";

    try {
        const response = await fetch("/api/experiment/start", {
            method: "POST"
        });

        if (!response.ok) {
            throw new Error("Could not start experiment.");
        }

        const data = await response.json();

        sessionId = data.session_id;
        numbers.push(String(data.first_number));

        await showNumber();

    } catch (error) {
        instruction.textContent = error.message;
        startButton.disabled = false;
    }
}


async function showNumber() {
    currentNumber++;

    if (currentNumber === 2) {
        const response = await fetch(
            `/api/experiment/${sessionId}/second`
        );

        if (!response.ok) {
            throw new Error("Could not retrieve second number.");
        }

        const data = await response.json();
        numbers.push(String(data.second_number));
    }

    instruction.textContent =
        `Memorize number ${currentNumber}. Press Done when ready.`;

    numberDisplay.textContent = numbers[currentNumber - 1];

    learningStartedAt = performance.now();

    doneButton.hidden = false;
    doneButton.disabled = false;
}


async function finishLearning() {
    doneButton.disabled = true;

    const elapsed = Math.round(performance.now() - learningStartedAt);
    learningTimes.push(elapsed);

    numberDisplay.textContent = "";
    doneButton.hidden = true;

    if (currentNumber === 1) {
        instruction.textContent = "Get ready for the second number.";

        await new Promise(resolve => setTimeout(resolve, 500));

        await showNumber();

    } else {
        startRecall();
    }
}


function startRecall() {
    instruction.textContent = "Now recall the numbers.";
    recallForm.hidden = false;

    recallStep = 1;
    showRecallQuestion();
}


function showRecallQuestion() {
    recallLabel.textContent =
        recallStep === 1
            ? "What was the first number?"
            : "What was the second number?";

    answerInput.value = "";
    answerInput.focus();

    recallStartedAt = performance.now();
}


recallForm.addEventListener("submit", async function(event) {
    event.preventDefault();

    const answer = answerInput.value.trim();

    if (!/^\d{8}$/.test(answer)) {
        status.textContent = "Please enter exactly 8 digits.";
        return;
    }

    answers.push(answer);

    const elapsed = Math.round(performance.now() - recallStartedAt);
    recallTimes.push(elapsed);

    if (recallStep === 1) {
        recallStep = 2;
        showRecallQuestion();
        return;
    }

    recallForm.hidden = true;
    instruction.textContent = "Saving results...";

    await submitResults();
});


async function submitResults() {
    try {
        const response = await fetch(
            `/api/experiment/${sessionId}/complete`,
            {
                method: "POST",
                headers: {
                    "Content-Type": "application/json"
                },
                body: JSON.stringify({
                    answers: answers,
                    timings: {
                        learning: learningTimes,
                        recall: recallTimes
                    }
                })
            }
        );

        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || "Could not save results.");
        }

        instruction.textContent = "Experiment completed!";
        status.textContent = "Your results have been saved.";

    } catch (error) {
        instruction.textContent = "Could not save your results.";
        status.textContent = error.message;
    }
}


startButton.addEventListener("click", startExperiment);
doneButton.addEventListener("click", finishLearning);