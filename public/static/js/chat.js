const sidebarPanel = document.querySelector('.sidebar');
const sidebar = document.querySelector('.sidebar img');
const roomList = document.getElementById('rooms-list');
const createRoomButton = document.getElementById('createRoom');
const searchRoomBar = document.getElementById('search-room');
const sendMessage = document.getElementById('send-message-form');
const chat = document.getElementById('message-area');
const overlay = document.querySelector('.overlay');
const sidebarWindow = document.querySelector('.sidebar-options');
const logoutButton = document.querySelector('.sidebar-options button');

let isOpen = false;
let rooms = [];
let pendingRoom = '';
let activeRoom = '';
let socket = new WebSocket('/ws');

socket.onopen = () => {
    renderRoomsList();
};

socket.onmessage = (msg) => {
    let message = JSON.parse(msg.data);
    if (message.notice) {
        socket.onclose = null;
        socket.close();
        handleClientError('Signed out', 'LoquiHub was opened in another tab. Redirecting...');
        setTimeout(() => location.assign('/'), 3000);
        return;
    }
    renderMessage(message);
    chat.scrollTop = chat.scrollHeight;
};

socket.onerror = (err) => {
    handleClientError('Connection Failed', 'Unable to connect. Redirecting...');
};

socket.onclose = () => {
    location.assign('/');
}

function closeSideBarWindow() {
    overlay.addEventListener('click', () => {
        if (isOpen) {
            sidebarPanel.style.zIndex = 1;
            sidebarWindow.style.zIndex = 0;
            sidebarWindow.classList.remove('animate-sidebar', 'animate-sidebar-reverse');
            sidebarWindow.classList.add('animate-sidebar-reverse');
            overlay.style.display = 'none';
            isOpen = false;
        }
    }, { once: true });
}

sidebar.addEventListener('click', () => {
    sidebarWindow.classList.remove('animate-sidebar', 'animate-sidebar-reverse');

    if (isOpen) {
        sidebarPanel.style.zIndex = 1;
        sidebarWindow.style.zIndex = 0;
        sidebarWindow.classList.add('animate-sidebar-reverse');
        overlay.style.display = 'none';
    }
    else {
        sidebarPanel.style.zIndex = 15;
        sidebarWindow.style.zIndex = 10;
        sidebarWindow.classList.add('animate-sidebar');
        overlay.style.display = 'block';
        closeSideBarWindow();
    }

    isOpen = !isOpen;
});

logoutButton.addEventListener('click', async () => {
    await fetch('/chat/logout');
    socket.close();
    location.assign('/');
});

createRoomButton.addEventListener('click', () => {
    newRoomInput();
})

document.querySelector('.create-room form').addEventListener('submit', (event) => {
    event.preventDefault();
    let room_name = document.querySelector('.create-room input#name').value;
    let room_password = document.querySelector('.create-room input#new_password').value;
    createNewRoom(room_name, room_password);
});

document.querySelector('.enter-room form').addEventListener('submit', (event) => {
    event.preventDefault();
    let room_password = document.querySelector('.enter-room input#password').value;
    renderRoom(pendingRoom, room_password);
});

function closeDialogs() {
    const createRoom = document.querySelector('.create-room');
    const enterRoom = document.querySelector('.enter-room');
    if (createRoom.style.display !== 'block' && enterRoom.style.display !== 'block') {
        return;
    }
    createRoom.style.display = 'none';
    enterRoom.style.display = 'none';
    document.querySelector('.create-room input#name').value = '';
    document.querySelector('.create-room input#new_password').value = '';
    document.querySelector('.enter-room input#password').value = '';
    overlay.style.display = 'none';
}

overlay.addEventListener('click', closeDialogs);

document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') {
        closeDialogs();
    }
});

document.querySelectorAll('.message-box .cancel').forEach(button => {
    button.addEventListener('click', closeDialogs);
});

searchRoomBar.addEventListener('submit', async (event) => {
    event.preventDefault();
    let room = document.getElementById('searchbar').value.trim();
    if (room === '') {
        return;
    }
    if (!await roomExists(room)) {
        return;
    }
    if (!await roomMember(room)) {
        roomAuth(room);
    }
    else {
        renderRoom(room, '');
    }
    document.getElementById('searchbar').value = '';
});

document.querySelector('#rooms-list').addEventListener('click', (event) => { // Correction to be done
    const div = event.target.closest('div');
    if (!div || !document.querySelector('#rooms-list').contains((div))) return;
    const para = div.querySelector('p');
    if (!para) return;

    const room_name = para.textContent;
    renderRoom(room_name, '');
})

sendMessage.addEventListener('submit', (event) => {
    event.preventDefault();
    let message = document.getElementById('message-input').value;

    if (message === '') {
        return;
    }

    socket.send(JSON.stringify({ message: message }));
    document.getElementById('message-input').value = '';
})

async function getRoomsList() {
    try {
        const response = await fetch('/chat/roomsList');
        if (response.status >= 500) {
            handleServerError();
            return;
        }
        else if (response.status === 429) {
            handleNetworkError('Too many requests, wait for 5 seconds');
            return;
        }
        const data = await response.json();
        rooms = data.rooms;
        rooms.sort((a, b) => a.name.localeCompare(b.name));
    }
    catch (error) {
        handleNetworkError(error);
    }
}

async function renderRoomsList() {
    roomList.innerHTML = '';
    await getRoomsList();
    rooms.forEach(room => {
        let roomDiv = document.createElement('div');
        let name = document.createElement('p');
        let admin = document.createElement('span');

        name.textContent = room.name;
        admin.textContent = 'created by ' + room.admin;
        if (room.name === activeRoom) {
            roomDiv.classList.add('active');
        }
        roomDiv.dataset.initial = initialOf(room.name);
        roomDiv.style.setProperty('--avatar', avatarColor(room.name));

        roomDiv.appendChild(name);
        roomDiv.appendChild(admin);

        roomList.appendChild(roomDiv);
    });
}

function newRoomInput() {
    overlay.style.display = 'block';
    document.querySelector('.create-room').style.display = 'block';
    document.querySelector('.create-room input#name').focus();
}

async function createNewRoom(name, password) {
    try {
        const response = await fetch('/chat/createRoom', {
            method: 'POST',
            body: JSON.stringify({ name: name, password: password }),
            headers: { 'Content-Type': 'application/json' }
        });

        if (response.status >= 500) {
            handleServerError();
            return;
        }
        else if (response.status === 409) {
            handleClientError('Room already exists', `New room '${name}' cannot be created as it already exists`);
            return;
        }
        else if (response.status === 400) {
            handleClientError('Invalid room', 'Room name (up to 50 characters) and password are required');
            return;
        }
        else if (response.status === 429) {
            handleNetworkError('Too many requests, wait for 5 seconds');
        }
        else if (response.status === 200) {
            document.querySelector('.chatroom').style.display = 'flex';
            document.querySelector('.buffer').style.display = 'none';
            document.querySelector('.description-bar span').textContent = name;
            activeRoom = name;
            overlay.style.display = 'none';
            chat.innerHTML = '';
            chat.scrollTop = chat.scrollHeight;
            renderRoomsList();
        }

        document.querySelector('.create-room input#name').value = '';
        document.querySelector('.create-room input#new_password').value = '';
        document.querySelector('.create-room').style.display = 'none';
    }
    catch (error) {
        handleNetworkError(error);
    }
}

async function roomMember(name) {
    await getRoomsList();
    return rooms.some(room => room.name === name);
}

async function roomExists(room) {
    try {
        const response = await fetch('/chat/roomExists', {
            method: 'POST',
            body: JSON.stringify({ name: room }),
            headers: { 'Content-Type': 'application/json' }
        });
        if (response.status >= 500) {
            handleServerError();
            return false;
        }
        else if (response.status === 404) {
            handleClientError('Room not found', `Room '${room}' does not exist`);
            return false;
        }
        else if (response.status !== 200) {
            handleServerError();
            return false;
        }
        else if (response.status === 429) {
            handleNetworkError('Too many requests, wait for 5 seconds');
            return false;
        }
        return true;
    }
    catch (err) {
        handleNetworkError(err);
        return false;
    }
}

function roomAuth(room_name) {
    pendingRoom = room_name;
    overlay.style.display = 'block';
    document.querySelector('.enter-room p').textContent = room_name;
    document.querySelector('.enter-room').style.display = 'block';
    document.querySelector('.enter-room input#password').focus();
}

async function renderRoom(name, password) {
    let response;
    try {
        response = await fetch('/chat/joinRoom', {
            method: 'POST',
            body: JSON.stringify({ name: name, password: password }),
            headers: { 'Content-Type': 'application/json' }
        });
    }
    catch (error) {
        handleNetworkError(error);
        return;
    }

    if (response.status >= 500) {
        handleServerError();
        return;
    }
    else if (response.status === 404) {
        handleClientError('Room not found', `Room '${name}' does not exist`);
    }
    else if (response.status === 401) {
        handleClientError('Invalid password', `You are not authorized to enter room '${name}'`);
    }
    else if (response.status === 429) {
        handleNetworkError('Too many requests, wait for 5 seconds');
    }
    else if (response.status === 200) {
        const data = await response.json();
        document.querySelector('.chatroom').style.display = 'flex';
        document.querySelector('.buffer').style.display = 'none';
        document.querySelector('.description-bar span').textContent = name;
        activeRoom = name;
        overlay.style.display = 'none';
        renderRoomsList();
        chat.innerHTML = '';
        data.messages.forEach((message) => {
            renderMessage(message);
        });
        chat.scrollTop = chat.scrollHeight;
    }

    document.querySelector('.enter-room input#password').value = '';
    document.querySelector('.enter-room').style.display = 'none';
}

function renderMessage(message) {
    let div = document.createElement('div');
    let title = document.createElement('p');
    let para = document.createElement('p');
    let time = document.createElement('span');

    para.textContent = message.text;
    para.classList.add('data');
    time.textContent = new Date(message.time).toLocaleString();
    if (message.isSelf) {
        div.classList.add('right');
    }
    else {
        div.classList.add('left');
        div.dataset.initial = initialOf(message.sender);
        div.style.setProperty('--avatar', avatarColor(message.sender));
        title.innerText = message.sender;
        title.classList.add('title');
        div.appendChild(title);
    }
    div.appendChild(para);
    div.appendChild(time);

    chat.appendChild(div);
}

function initialOf(name) {
    const first = [...name.trim()][0];
    return first ? first.toUpperCase() : '?';
}

function avatarColor(name) {
    let hash = 0;
    for (const char of name) {
        hash = (hash * 31 + char.charCodeAt(0)) % 360;
    }
    return `hsl(${hash}, 55%, 45%)`;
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