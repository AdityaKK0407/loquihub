const loginForm = document.getElementById('loginForm');
const errorMessage = document.getElementById('errorMessage');
const forgotPassword = document.getElementById('forgot');
const username = document.getElementById('username');
const password = document.getElementById('password');
const otpInputs = document.querySelectorAll('.inputs input');
let otp = Array(6).fill('-');

otpInputs.forEach((input, index) => {
    input.addEventListener('keydown', (event) => {
        if (event.repeat) {
            event.preventDefault();
            return;
        }
        if (/^[0-9a-zA-Z]$/.test(event.key)) {
            input.value = event.key;
            otp[index] = event.key;
            if (index < otpInputs.length - 1) {
                otpInputs[index + 1].focus();
            }
        }
        else if (event.key === 'Backspace') {
            input.value = '';
            if (index > 0) {
                otpInputs[index - 1].focus();
            }
        }
        else {
            return;
        }
        event.preventDefault();
    });
});

loginForm.addEventListener('submit', async (event) => {
    event.preventDefault();
    try {
        const response = await fetch('/loginAuth', {
            method: 'POST',
            body: JSON.stringify({ username: username.value, password: password.value }),
            headers: { 'Content-Type': 'application/json' }
        });

        if (response.status >= 500) {
            handleServerError();
        }
        else if (response.status === 401) {
            errorMessage.style.visibility = 'visible';
            errorMessage.textContent = 'Invalid Username or Password';
        }
        else if (response.status === 429) {
            handleNetworkError('Too many requests, wait for 5 seconds');
        }
        else if (response.status === 200) {
            location.assign('/chat');
        }
    }
    catch (error) {
        handleNetworkError(error);
    }
});

forgotPassword.addEventListener('click', async () => {
    otp = Array(6).fill('-');
    if (username.value === '') {
        errorMessage.style.visibility = 'visible';
        errorMessage.textContent = 'Enter your username to process email authentication';
        return;
    }
    
    const response = await fetch('/forgotPassword', {
        method: 'POST',
        body: JSON.stringify({ username: username.value }),
        headers: { 'Content-Type': 'application/json' }
    });
    
    if (response.status >= 500) {
        handleServerError();
        return;
    }
    else if (response.status === 429) {
        handleNetworkError('Too many requests, wait for 5 seconds');
        return;
    }
    
    document.querySelector('.overlay').style.display = 'block';
    document.querySelector('.email-auth').style.display = 'flex';
    
    acceptInput();
    setTimeout(() => {
        closeWindow();
    }, 10 * 60 * 1000);
});

function acceptInput() {
    const otpSubmitButton = document.querySelector('.email-auth button');
    
    otpSubmitButton.addEventListener('click', async () => {
        const response = await fetch('/verifyEmailAuth', {
            method: 'POST',
            body: JSON.stringify({ username: username.value, otp: otp.join('') }),
            headers: { 'Content-Type': 'application/json' }
        });

        if (response.status >= 500) {
            handleServerError();
        }
        else if (response.status === 401) {
            handleClientError('Unauthorized', 'Your OTP is invalid.');
        }
        else if (response.status === 410) {
            handleClientError('Timeout', 'Your request has been timed out. Please try again later');
        }
        else if (response.status === 429) {
            handleNetworkError('Too many requests, wait for 5 seconds');
        }
        else if (response.status === 200) {
            location.assign('/chat');
        }
        document.querySelector('.overlay').style.display = 'none';
        document.querySelector('.email-auth').style.display = 'none';
    }, { once: true });
}

function closeWindow() {
    document.querySelector('.overlay').style.display = 'none';
    document.querySelector('.email-auth').style.display = 'none';

    handleClientError('Timed Out', 'The OTP sent to your email address has expired. Please try again');
}

function handleClientError(title, message) {
    document.querySelector('.overlay').style.display = 'block';
    document.querySelector('.client').style.display = 'block';
    document.querySelector('.client p').textContent = title;
    document.querySelector('.client span').textContent = message;

    setTimeout(() => {
        document.querySelector('.overlay').style.display = 'none';
        document.querySelector('.client').style.display = 'none';
    }, 5000);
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