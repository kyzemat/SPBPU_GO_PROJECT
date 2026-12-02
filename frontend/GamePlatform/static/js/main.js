
const profileButton = document.getElementById("profileButton");
const profileMenu = document.getElementById("profileMenu");

if (profileButton && profileMenu) {

    // Открытие и закрытие меню
    profileButton.addEventListener("click", function () {
        profileMenu.classList.toggle("show");
    });

    // Закрытие при нажатии за пределами меню
    document.addEventListener("click", function (event) {

        if (
            !profileButton.contains(event.target) &&
            !profileMenu.contains(event.target)
        ) {
            profileMenu.classList.remove("show");
        }

    });

}
