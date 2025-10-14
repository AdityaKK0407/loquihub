const loginButton = document.getElementById("login");
const signinButton = document.getElementById("register");

loginButton.addEventListener("click", loginPage);
signinButton.addEventListener("click", registerPage);

function loginPage(event) {
    event.preventDefault();
    location.assign("/login");
}

function registerPage(event) {
    event.preventDefault();
    location.assign("/register");
}