# loquihub

# Table of Contents

- [About](#about)
- [Features](#features)
- [Technologies](#technologies)
- [Project Structure](#project-structure)
- [Contributions](#contributions)
- [License](#license)

# About

A modern, real-time chat server application built with Go. LoquiHub provides a robust backend for handling user authentication, secure chat messaging, and serving static web content.

# Features

- **User Authentication:** Secure user registration, login, and session management using session cookies and HTTP-only cookies.
- **Real-time Chat:** WebSocket-based communication for instant message delivery.
- **Rooms/Channels:** Support for multiple chat rooms to organize conversations.
- **Rate Limiting:** Protects against abuse and ensures fair usage of API endpoints.
- **Email Services:** Integration for sending emails (e.g., for account verification or password resets).
- **Static File Serving:** Serves HTML, CSS, and JavaScript files to render the client-side application.
- **Database Integration:** PostgreSQL for persistent data storage.
- **Redis Integration:** Used for rate limiting and OTP handling.

# Technologies

- **Backend:** Go (Golang)
- **Database:** PostgreSQL
- **Rate Limiting/Session Management:** Redis
- **Frontend:** HTML, CSS, JavaScript
- **WebSockets:** Gorilla WebSocket

# Project Structure

- `main.go`: Entry point of the application.
- `configs/`: Configuration files and environment variable loading.
- `controllers/`: Handlers for API routes (authentication, chat).
- `helpers/`: Utility functions (authentication, email, encryption, rate limiting).
- `initializers/`: Database and Redis connection initialization.
- `middleware/`: Custom middleware (authentication, rate limiting).
- `models/`: Database and Redis models/structs.
- `public/static/`: CSS, JS, and image file
- `public/templates/`: HTML templates served by the application.
- `routes/`: Defines all API endpoints and their respective handlers.
- `services/`: Business logic for chat (client, hub, room management).
- `views/`: Contains HTML email templates and response structures.

# Contributions

Contributions are welcome! Please feel free to open issues or submit pull requests.

# License

This project is licensed under the MIT License - see the [LICENSE.txt](LICENSE.txt) file for details.
