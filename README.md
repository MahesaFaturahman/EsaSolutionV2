# ESA Solution

## Overview
The ESA Solution is a full-stack application consisting of a frontend built with Angular and a backend developed in Go. This project is structured to facilitate the development of a modern web application with a clear separation of concerns between the client and server.

## Project Structure
The project is organized into two main directories: `client` and `server`.

### Client
The `client` directory contains the Angular frontend application. It includes:

- **src/app/components**: Contains reusable components such as About, Contact, Footer, Header, Hero, Portfolio, Services, and Shared components.
- **src/app/models**: Defines the data models used in the application.
- **src/app/services**: Contains services for API calls and business logic.
- **src/app/utils**: Utility functions and constants used throughout the application.
- **src/assets**: Contains static assets like images and styles.
- **src/environments**: Environment-specific configurations for development and production.
- **angular.json**: Angular workspace configuration.
- **package.json**: Lists dependencies and scripts for the Angular project.
- **tsconfig.json**: TypeScript configuration file.
- **Dockerfile**: Instructions for building the Docker image for the client application.

### Server
The `server` directory contains the Go backend application. It includes:

- **api/handlers**: Handlers for processing API requests related to contact, portfolio, and services.
- **api/middleware**: Middleware for authentication, CORS, and logging.
- **api/models**: Defines the data models for the backend.
- **config**: Configuration files for database and environment variables.
- **utils**: Helper functions for the backend.
- **go.mod**: Module definition and dependencies for the Go project.
- **main.go**: Entry point for the Go application.
- **Dockerfile**: Instructions for building the Docker image for the server application.

## Getting Started
To get started with the ESA Solution, follow these steps:

1. **Clone the repository**:
   ```
   git clone <repository-url>
   cd esa-solution
   ```

2. **Set up the environment**:
   Create a `.env` file in the root directory and configure the necessary environment variables.

3. **Run the client**:
   Navigate to the `client` directory and install dependencies:
   ```
   cd client
   npm install
   ng serve
   ```

4. **Run the server**:
   Navigate to the `server` directory and install dependencies:
   ```
   cd server
   go mod tidy
   go run main.go
   ```

5. **Access the application**:
   Open your browser and go to `http://localhost:4200` to view the Angular application.

## License
This project is licensed under the MIT License. See the LICENSE file for more details.

## Acknowledgments
- Thanks to the contributors and the community for their support and contributions to this project.