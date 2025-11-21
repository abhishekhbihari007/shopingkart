import React, { useState, useEffect } from 'react';
import Login from './components/Login';
import ListItems from './components/ListItems'; // We will create this next

function App() {
  // Check for an existing token to determine if the user is already logged in
  const [isLoggedIn, setIsLoggedIn] = useState(
    !!localStorage.getItem('userToken')
  );

  const handleLoginSuccess = () => {
    setIsLoggedIn(true);
  };
  
  const handleLogout = () => {
    localStorage.removeItem('userToken');
    localStorage.removeItem('userID');
    setIsLoggedIn(false);
  };

  return (
    <div className="App">
      <header style={{ padding: '10px 20px', backgroundColor: '#f0f0f0', borderBottom: '1px solid #ccc' }}>
          <h1>E-Commerce Shopping Portal</h1>
          {isLoggedIn && <button onClick={handleLogout}>Logout</button>}
      </header>
      
      {/* 1. Show Login screen if not logged in */}
      {!isLoggedIn && <Login onLoginSuccess={handleLoginSuccess} />}
      
      {/* 2. Show List Items screen if logged in */}
      {isLoggedIn && <ListItems />}
    </div>
  );
}

export default App;
