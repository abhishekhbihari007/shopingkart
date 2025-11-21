import React, { useState } from 'react';
import axios from 'axios';

// IMPORTANT: Replace this with your actual backend URL
const API_BASE_URL = 'http://localhost:8080';

function Login({ onLoginSuccess }) {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');

  const handleSubmit = async (e) => {
    e.preventDefault();
    try {
      // 1. Call the Login API
      const response = await axios.post(`${API_BASE_URL}/users/login`, {
        username,
        password,
      });

      const { token, user_id } = response.data;

      // 2. Store the token and user ID (in local storage for persistence)
      localStorage.setItem('userToken', token);
      localStorage.setItem('userID', user_id);

      // 3. Navigate to the List Items screen
      onLoginSuccess(); 

    } catch (error) {
      // 4. Handle login failure
      const errorMessage = error.response?.data?.error || 'Login failed due to network error.';
      window.alert(`Invalid username/password: ${errorMessage}`); // Show window.alert() on failure [cite: 75]
    }
  };

  return (
    <div style={{ padding: '20px', maxWidth: '400px', margin: '50px auto', border: '1px solid #ccc' }}>
      <h2>User Login</h2>
      <form onSubmit={handleSubmit}>
        <div>
          <label>Username:</label>
          <input
            type="text"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
            style={{ marginBottom: '10px', width: '100%', padding: '8px' }}
          />
        </div>
        <div>
          <label>Password:</label>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            style={{ marginBottom: '20px', width: '100%', padding: '8px' }}
          />
        </div>
        <button type="submit" style={{ padding: '10px 15px', backgroundColor: 'blue', color: 'white', border: 'none' }}>
          Login to View Items
        </button>
      </form>
    </div>
  );
}

export default Login;
