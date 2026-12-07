
const spinButton = document.getElementById("spinButton");
const result = document.getElementById("result");
const slotTrack = document.getElementById("slotTrack");
const gamesData = document.getElementById("gamesData");

const games = gamesData
    ? Array.from(gamesData.querySelectorAll(".game-name"))
        .map(element => element.textContent.trim())
        .filter(game => game !== "")
    : [];

const ITEM_WIDTH = window.matchMedia("(max-width: 600px)").matches
    ? 200
    : 240;

const GAP = 12;
const STEP = ITEM_WIDTH + GAP;
const REPEATS = 8;

let isSpinning = false;

function createSlot() {
    if (!slotTrack || games.length === 0) return;

    slotTrack.innerHTML = "";

    for (let i = 0; i < REPEATS; i++) {
        games.forEach(game => {
            const item = document.createElement("div");

            item.className = "slot-item";
            item.textContent = game;

            slotTrack.appendChild(item);
        });
    }
}

async function spinSlot() {
    if (isSpinning || !spinButton || !result || !slotTrack) return;

    if (games.length === 0) {
        result.textContent = "Нет доступных игр для прокрутки.";
        return;
    }

    isSpinning = true;
    spinButton.disabled = true;
    result.textContent = "🎰 Получаем результат...";

    try {
        // Сервер сам выбирает случайную игру.
        const response = await fetch("/select-game", {
            method: "POST"
        });

        if (!response.ok) {
            const errorText = await response.text();
            throw new Error(errorText || "Не удалось запустить рулетку");
        }

        const data = await response.json();
        const selectedGame = data.game;

        const selectedIndex = games.indexOf(selectedGame);

        if (selectedIndex === -1) {
            throw new Error("Сервер вернул неизвестную игру");
        }

        result.textContent = "🎰 Барабан вращается...";

        // Сбрасываем барабан.
        slotTrack.style.transition = "none";
        slotTrack.style.transform = "translateX(0px)";

        void slotTrack.offsetWidth;

        // Выбираем нужную игру в одном из повторений.
        const targetIndex = games.length * 5 + selectedIndex;
        const targetPosition = targetIndex * STEP;

        // Запускаем анимацию.
        slotTrack.style.transition =
            "transform 5.5s cubic-bezier(0.12, 0.75, 0.12, 1)";

        slotTrack.style.transform =
            `translateX(-${targetPosition}px)`;

        // Ждём окончания анимации.
        await new Promise(resolve => setTimeout(resolve, 5600));

        result.textContent = "🎉 Твоя следующая игра: " + selectedGame;

    } catch (error) {
        console.error("Ошибка рулетки:", error);
        result.textContent = "Ошибка: " + error.message;

    } finally {
        spinButton.disabled = true;
        spinButton.textContent = "Рулетка завершена";
        isSpinning = false;
    }
}

if (slotTrack) {
    createSlot();
}

if (spinButton) {
    spinButton.addEventListener("click", spinSlot);
}
