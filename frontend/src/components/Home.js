import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import axios from 'axios';
import './Home.css';

const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

function Home({ setRoomData, setUsername }) {
  const [activeTab, setActiveTab] = useState('create');
  const [formData, setFormData] = useState({
    username: '',
    roomName: '',
    roomCode: ''
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const navigate = useNavigate();

  const handleInputChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value
    });
    setError('');
  };

  const handleCreateRoom = async (e) => {
    e.preventDefault();
    if (!formData.username || !formData.roomName) {
      setError('Please fill in all fields');
      return;
    }

    setLoading(true);
    setError('');

    try {
      const response = await axios.post(`${API_URL}/rooms`, {
        roomName: formData.roomName,
        username: formData.username
      });

      setRoomData(response.data);
      setUsername(formData.username);
      navigate(`/chat/${response.data.roomCode}`);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to create room');
    } finally {
      setLoading(false);
    }
  };

  const handleJoinRoom = async (e) => {
    e.preventDefault();
    if (!formData.username || !formData.roomCode) {
      setError('Please fill in all fields');
      return;
    }

    setLoading(true);
    setError('');

    try {
      const response = await axios.post(`${API_URL}/rooms/join`, {
        roomCode: formData.roomCode.toUpperCase(),
        username: formData.username
      });

      setRoomData(response.data);
      setUsername(formData.username);
      navigate(`/chat/${response.data.roomCode}`);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to join room');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="home-container fade-in">
      <div className="home-card">
        <div className="home-header">
          <h1>💬 Real-Time Chat</h1>
          <p>Connect instantly with friends and colleagues</p>
        </div>

        <div className="tab-container">
          <button
            className={`tab ${activeTab === 'create' ? 'active' : ''}`}
            onClick={() => setActiveTab('create')}
          >
            Create Room
          </button>
          <button
            className={`tab ${activeTab === 'join' ? 'active' : ''}`}
            onClick={() => setActiveTab('join')}
          >
            Join Room
          </button>
        </div>

        {error && <div className="error-message">{error}</div>}

        {activeTab === 'create' ? (
          <form onSubmit={handleCreateRoom} className="form">
            <div className="form-group">
              <label htmlFor="username">Your Name</label>
              <input
                type="text"
                id="username"
                name="username"
                placeholder="Enter your name"
                value={formData.username}
                onChange={handleInputChange}
                maxLength={20}
                required
              />
            </div>
            <div className="form-group">
              <label htmlFor="roomName">Room Name</label>
              <input
                type="text"
                id="roomName"
                name="roomName"
                placeholder="Enter room name"
                value={formData.roomName}
                onChange={handleInputChange}
                maxLength={30}
                required
              />
            </div>
            <button type="submit" className="submit-btn" disabled={loading}>
              {loading ? 'Creating...' : 'Create Room'}
            </button>
          </form>
        ) : (
          <form onSubmit={handleJoinRoom} className="form">
            <div className="form-group">
              <label htmlFor="username-join">Your Name</label>
              <input
                type="text"
                id="username-join"
                name="username"
                placeholder="Enter your name"
                value={formData.username}
                onChange={handleInputChange}
                maxLength={20}
                required
              />
            </div>
            <div className="form-group">
              <label htmlFor="roomCode">Room Code</label>
              <input
                type="text"
                id="roomCode"
                name="roomCode"
                placeholder="Enter 6-digit code"
                value={formData.roomCode}
                onChange={handleInputChange}
                maxLength={6}
                style={{ textTransform: 'uppercase' }}
                required
              />
            </div>
            <button type="submit" className="submit-btn" disabled={loading}>
              {loading ? 'Joining...' : 'Join Room'}
            </button>
          </form>
        )}

        <div className="features">
          <div className="feature">
            <span className="feature-icon">🚀</span>
            <span>Real-time messaging</span>
          </div>
          <div className="feature">
            <span className="feature-icon">🔒</span>
            <span>Private rooms</span>
          </div>
          <div className="feature">
            <span className="feature-icon">👥</span>
            <span>Multi-user support</span>
          </div>
        </div>
      </div>
    </div>
  );
}

export default Home;
