const loginButton = document.getElementById("login");
const signinButton = document.getElementById("register");
const startNowButton = document.getElementById("start-now");

loginButton.addEventListener("click", loginPage);
signinButton.addEventListener("click", registerPage);
startNowButton.addEventListener("click", loginPage);

function loginPage(event) {
    event.preventDefault();
    location.assign("/login");
}

function registerPage(event) {
    event.preventDefault();
    location.assign("/register");
}