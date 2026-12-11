const registerForm = document.getElementById('registerForm');
const errorMessage = document.getElementById('errorMessage');
const passwordField = document.getElementById('password');

passwordField.addEventListener('input', (event) => {
    event.preventDefault();
    let password = passwordField.value;
    passwordField.classList.remove('weak', 'fair', 'strong');
    errorMessage.classList.remove('weakText', 'fairText', 'strongText');
    if (password === '') {
        errorMessage.style.visibility = 'hidden';
        errorMessage.classList.add('weakText');
        return;
    }
    let strength = checkStrength(password);
    errorMessage.style.visibility = 'visible';
    switch (strength) {
        case 1:
            passwordField.classList.add('weak');
            errorMessage.classList.add('weakText');
            errorMessage.textContent = 'Password is weak';
            break;
        case 2:
            passwordField.classList.add('fair');
            errorMessage.classList.add('fairText');
            errorMessage.textContent = 'Password is good';
            break;
        case 3:
            passwordField.classList.add('strong');
            errorMessage.classList.add('strongText');
            errorMessage.textContent = 'Password is strong';
            break;
    }
});

registerForm.addEventListener('submit', async (event) => {
    event.preventDefault();
    const username = document.getElementById('username').value;
    const password = document.getElementById('password').value;
    const re_password = document.getElementById('re-password').value;
    const email = document.getElementById('email').value;
    
    errorMessage.classList.remove('weakText', 'fairText', 'strongText');

    if (password !== re_password) {
        errorMessage.style.visibility = 'visible';
        errorMessage.innerText = 'Your password and confirmation password must be the same';
        return;
    }

    if (checkEmail(email) === false) {
        errorMessage.style.visibility = 'visible';
        errorMessage.innerText = 'Invalid email address provided';
        return;
    }

    try {
        const response = await fetch('/registerAuth', {
            method: 'POST',
            body: JSON.stringify({ username: username, password: password, email: email }),
            headers: { 'Content-Type': 'application/json' }
        });

        if (response.status >= 500) {
            handleServerError();
        }
        else if (response.status === 400) {
            errorMessage.style.visibility = 'visible';
            errorMessage.innerText = 'Username must be up to 50 characters and password 8 to 16 characters';
        }
        else if (response.status === 409) {
            errorMessage.style.visibility = 'visible';
            errorMessage.innerText = 'Username already exists';
        }
        else if (response.status === 422) {
            errorMessage.style.visibility = 'visible';
            errorMessage.innerText = 'Email address does not exist';
        }
        else if (response.status === 429) {
            handleNetworkError('Too many requests, wait for 5 seconds');
        }
        else if (response.status === 200) {
            location.assign('/chat');
        }
    }
    catch (error) {
        handleNetworkError(error)
    }
});

function checkStrength(pass) {
    const char_num = /^(?=.*[a-z])(?=.*[A-Z])(?=.*[0-9])(?!.* ).{1,}$/;
    const char_symbol = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\W)(?!.* ).{1,}$/;
    const char_num_symbol = /^(?=.*[a-z])(?=.*[A-Z])(?=.*[0-9])(?=.*\W)(?!.* ).{1,}$/;

    if (char_num_symbol.test(pass)) return 3;
    if (char_symbol.test(pass) || char_num.test(pass)) return 2;
    return 1;
}

function checkEmail(email) {
    let pattern = /^[a-zA-Z0-9_-]+@[a-z]+\.[a-z]+$/;
    return pattern.test(email);
}

function handleServerError() {
    document.querySelector('.overlay').style.display = 'block';
    document.querySelector('.server').style.display = 'block';

    setTimeout(() => {
        document.querySelector('.overlay').style.display = 'none';
        document.querySelector('.server').style.display = 'none';
    }, 5000);
}

function handleNetworkError(message) {
    document.querySelector('.overlay').style.display = 'block';
    document.querySelector('.network').style.display = 'block';
    document.querySelector('.network span').textContent = message;

    setTimeout(() => {
        document.querySelector('.overlay').style.display = 'none';
        document.querySelector('.network').style.display = 'none';
    }, 5000);
}