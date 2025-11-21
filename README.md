# Shopping Cart Project

A full-stack e-commerce shopping cart application built with a Go backend (using Gin and GORM) and a React frontend (using Vite). The application allows users to register, log in, browse items, add items to a cart, checkout to place orders, and view cart contents and order history.

## Features

- **User Authentication**: Register new users and log in with username/password. Tokens are used for session management.
- **Item Management**: Admins can create items (protected endpoint). Public listing of available items.
- **Cart Functionality**: Add items to cart, view cart contents, and checkout to convert cart to an order.
- **Order History**: View past orders.
- **Responsive UI**: Simple React-based interface for login and item browsing.

## Tech Stack

- **Backend**: Go, Gin (web framework), GORM (ORM), SQLite (database)
- **Frontend**: React, Vite (build tool), Axios (HTTP client)
- **Authentication**: JWT-like token (simple string token for demo)

## Prerequisites

- Go 1.19+ installed
- Node.js 16+ and npm installed
- Git (for cloning if needed)

## Installation and Setup

### Backend Setup

1. Navigate to the backend directory:
   ```
   cd shopping-cart-backend
   ```

2. Install dependencies:
   ```
   go mod tidy
   ```

3. Run the backend server:
   ```
   go run main.go
   ```
   The server will start on `http://localhost:8080`.

   **Note**: If you encounter CGO compilation errors (e.g., 64-bit mode issues), you may need to install a compatible GCC or set `CGO_ENABLED=0` and use a pure Go SQLite driver if available. For demo purposes, ensure your environment supports CGO.

### Frontend Setup

1. Navigate to the frontend directory:
   ```
   cd frontend
   ```

2. Install dependencies:
   ```
   npm install
   ```

3. Run the development server:
   ```
   npm run dev
   ```
   The app will be available at `http://localhost:5173`.

## Usage

1. **Register/Login**: Open the frontend in a browser. If not logged in, you'll see the login screen. Use the backend's `/users` endpoint to register a new user first (via Postman or curl), then log in.

2. **Browse Items**: After login, view the list of items. Click on an item to add it to your cart.

3. **Cart and Checkout**: Use the "Cart" button to view cart contents, "Checkout" to place an order, and "Order History" to see past orders.

4. **Logout**: Click the logout button in the header to clear the session.

## API Endpoints

The backend provides the following REST API endpoints. All protected endpoints require an `Authorization: Bearer <token>` header, where `<token>` is obtained from the login response.

### Public Endpoints

- **POST /users**  
  Register a new user.  
  Body: `{"username": "string", "password": "string"}`  
  Response: User creation success with user_id.

- **POST /users/login**  
  Authenticate a user.  
  Body: `{"username": "string", "password": "string"}`  
  Response: `{"message": "Login successful", "user_id": number, "username": "string", "token": "string"}`

- **GET /items**  
  List all available items.  
  Response: `{"items": [{"id": number, "name": "string", "status": "string"}]}`

### Protected Endpoints (Require Auth Token)

- **POST /items**  
  Create a new item (admin/store owner action).  
  Body: `{"name": "string", "status": "string"}`  
  Response: Item creation success.

- **POST /carts**  
  Add an item to the user's cart.  
  Body: `{"item_id": number}`  
  Response: Item added to cart.

- **GET /carts**  
  View the user's cart contents.  
  Response: `{"cart": {...}, "cart_items_count": number}` (includes CartItems array with cart_id and item_id).

- **POST /orders**  
  Checkout: Convert the current cart to an order.  
  Response: Order placed successfully.

- **GET /orders**  
  View the user's order history.  
  Response: `{"orders": [{"id": number, ...}]}`

## Testing with Postman

1. Download and install [Postman](https://www.postman.com/).

2. Import the provided Postman collection: `shopping-cart-api.postman_collection.json` (located in the project root).

3. Set up an environment in Postman:
   - Create a new environment named "Shopping Cart".
   - Add a variable `baseURL` with value `http://localhost:8080`.
   - Add a variable `token` (initially empty).

4. Start the backend server.

5. Use the collection:
   - First, run "Register User" or "Login" to get a token. Copy the token from the response and set it in the `token` environment variable.
   - For protected requests, the collection uses `{{token}}` in the Authorization header.
   - Test all endpoints: Register/Login, List Items, Add to Cart, View Cart, Checkout, View Orders.

   Example flow:
   - Register a user.
   - Login to get token.
   - List items.
   - Add an item to cart.
   - View cart.
   - Checkout.
   - View order history.

## Database

The backend uses SQLite (`shopping_cart.db`) for data persistence. The database is initialized automatically on first run.

## Notes

- This is a demo application. In production, use proper JWT tokens, HTTPS, input validation, and security measures.
- The frontend assumes the backend is running on `localhost:8080`. Update `API_BASE_URL` in `frontend/src/components/Login.jsx` and `ListItems.jsx` if needed.
- For issues with running the backend, ensure Go and GCC are properly configured for your system.

## License

This project is for educational purposes.
