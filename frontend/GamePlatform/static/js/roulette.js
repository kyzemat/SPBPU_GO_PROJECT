
const spinButton = document.getElementById("spinButton");
const result = document.getElementById("result");
const rouletteCircle = document.getElementById("rouletteCircle");

if (spinButton && result) {

    spinButton.addEventListener("click", function () {

        result.textContent = "Рулетка скоро будет готова!";

        if (rouletteCircle) {
            rouletteCircle.textContent = "🎰";
        }

    });

}
