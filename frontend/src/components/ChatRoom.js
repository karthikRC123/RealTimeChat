import React, { useState, useEffect, useRef } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import axios from 'axios';
import './ChatRoom.css';

const WS_URL = process.env.REACT_APP_WS_URL || 'ws://localhost:8080/api/ws';
const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

function ChatRoom({ roomData, username }) {
  const [messages, setMessages] = useState([]);
  const [inputMessage, setInputMessage] = useState('');
  const [connected, setConnected] = useState(false);
  const [userCount, setUserCount] = useState(roomData?.userCount || 0);
  const [loading, setLoading] = useState(true);
  const wsRef = useRef(null);
  const messagesEndRef = useRef(null);
  const navigate = useNavigate();
  const { roomCode } = useParams();

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  // Load message history when component mounts
  useEffect(() => {
    const loadMessageHistory = async () => {
      try {
        const response = await axios.get(`${API_URL}/rooms/${roomCode}/messages?limit=100`);
        if (response.data.messages && response.data.messages.length > 0) {
          setMessages(response.data.messages);
        }
      } catch (error) {
        console.error('Failed to load message history:', error);
      } finally {
        setLoading(false);
      }
    };

    loadMessageHistory();
  }, [roomCode]);

  useEffect(() => {
    // Connect to WebSocket
    const ws = new WebSocket(`${WS_URL}/${roomCode}?username=${encodeURIComponent(username)}`);
    wsRef.current = ws;

    ws.onopen = () => {
      console.log('WebSocket connected');
      setConnected(true);
    };

    ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data);
        // Avoid duplicate messages by checking if message already exists
        setMessages(prev => {
          const isDuplicate = prev.some(m => 
            m.content === message.content && 
            m.username === message.username && 
            Math.abs(new Date(m.timestamp) - new Date(message.timestamp)) < 1000
          );
          return isDuplicate ? prev : [...prev, message];
        });

        // Update user count on join/leave
        if (message.type === 'join') {
          setUserCount(prev => prev + 1);
        } else if (message.type === 'leave') {
          setUserCount(prev => Math.max(0, prev - 1));
        }
      } catch (error) {
        console.error('Failed to parse message:', error);
      }
    };

    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
      setConnected(false);
    };

    ws.onclose = () => {
      console.log('WebSocket disconnected');
      setConnected(false);
    };

    // Cleanup on unmount
    return () => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.close();
      }
    };
  }, [roomCode, username]);

  const handleSendMessage = (e) => {
    e.preventDefault();
    
    if (!inputMessage.trim() || !connected) return;

    const message = {
      type: 'message',
      content: inputMessage.trim(),
      username: username,
      roomCode: roomCode,
      timestamp: new Date().toISOString()
    };

    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(message));
      setInputMessage('');
    }
  };

  const handleLeaveRoom = () => {
    if (wsRef.current) {
      wsRef.current.close();
    }
    navigate('/');
  };

  const copyRoomCode = () => {
    navigator.clipboard.writeText(roomCode);
    alert('Room code copied to clipboard!');
  };

  const formatTime = (timestamp) => {
    const date = new Date(timestamp);
    return date.toLocaleTimeString('en-US', { 
      hour: '2-digit', 
      minute: '2-digit' 
    });
  };

  return (
    <div className="chat-container fade-in">
      <div className="chat-header">
        <div className="chat-header-left">
          <h2>{roomData.roomName}</h2>
          <div className="room-info">
            <span className="room-code" onClick={copyRoomCode} title="Click to copy">
              🔑 {roomCode}
            </span>
            <span className="user-count">
              👥 {userCount} {userCount === 1 ? 'user' : 'users'}
            </span>
            <span className={`status ${connected ? 'connected' : 'disconnected'}`}>
              {connected ? '🟢 Connected' : '🔴 Disconnected'}
            </span>
          </div>
        </div>
        <button className="leave-btn" onClick={handleLeaveRoom}>
          Leave Room
        </button>
      </div>

      <div className="messages-container">
        {loading ? (
          <div className="empty-state">
            <p>⏳ Loading messages...</p>
          </div>
        ) : messages.length === 0 ? (
          <div className="empty-state">
            <p>👋 Welcome to the chat room!</p>
            <p>Start the conversation by sending a message below.</p>
          </div>
        ) : (
          messages.map((msg, index) => (
            <div
              key={index}
              className={`message ${msg.type} ${msg.username === username ? 'own-message' : ''}`}
            >
              {msg.type === 'message' ? (
                <>
                  <div className="message-header">
                    <span className="message-username">
                      {msg.username === username ? 'You' : msg.username}
                    </span>
                    <span className="message-time">{formatTime(msg.timestamp)}</span>
                  </div>
                  <div className="message-content">{msg.content}</div>
                </>
              ) : (
                <div className="system-message">
                  <span>{msg.content}</span>
                  <span className="message-time">{formatTime(msg.timestamp)}</span>
                </div>
              )}
            </div>
          ))
        )}
        <div ref={messagesEndRef} />
      </div>

      <form className="message-input-container" onSubmit={handleSendMessage}>
        <input
          type="text"
          className="message-input"
          placeholder="Type your message..."
          value={inputMessage}
          onChange={(e) => setInputMessage(e.target.value)}
          disabled={!connected}
          maxLength={500}
        />
        <button 
          type="submit" 
          className="send-btn"
          disabled={!connected || !inputMessage.trim()}
        >
          Send 📤
        </button>
      </form>
    </div>
  );
}

export default ChatRoom;
