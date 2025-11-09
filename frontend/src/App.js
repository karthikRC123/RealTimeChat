import React, { useState } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import Home from './components/Home';
import ChatRoom from './components/ChatRoom';
import './App.css';

function App() {
  const [roomData, setRoomData] = useState(null);
  const [username, setUsername] = useState('');

  return (
    <Router>
      <div className="App">
        <Routes>
          <Route 
            path="/" 
            element={
              <Home 
                setRoomData={setRoomData} 
                setUsername={setUsername}
              />
            } 
          />
          <Route 
            path="/chat/:roomCode" 
            element={
              roomData && username ? (
                <ChatRoom 
                  roomData={roomData} 
                  username={username}
                />
              ) : (
                <Navigate to="/" replace />
              )
            } 
          />
        </Routes>
      </div>
    </Router>
  );
}

export default App;
