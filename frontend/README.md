# Frontend - Real-Time Chat UI

React-based frontend application with modern, responsive design for real-time messaging.

## Structure

```
frontend/
├── public/
│   └── index.html          # HTML template
├── src/
│   ├── components/
│   │   ├── Home.js         # Landing page with create/join room
│   │   ├── Home.css
│   │   ├── ChatRoom.js     # Chat interface
│   │   └── ChatRoom.css
│   ├── App.js              # Main application component
│   ├── App.css
│   ├── index.js            # Entry point
│   └── index.css           # Global styles
├── package.json            # Dependencies
└── Dockerfile              # Docker configuration
```

## Key Features

### Home Component
- Tab-based interface for creating or joining rooms
- Form validation
- Error handling
- Responsive design

### ChatRoom Component
- Real-time message display
- WebSocket connection management
- User presence tracking
- System notifications
- Message input with send functionality
- Connection status indicator

## Running Locally

```bash
# Install dependencies
npm install

# Start development server
npm start

# Build for production
npm run build
```

## Environment Variables

Create a `.env` file:

```
REACT_APP_API_URL=http://localhost:8080/api
REACT_APP_WS_URL=ws://localhost:8080/api/ws
```

## Styling

- Modern gradient design
- Smooth animations
- Mobile-responsive
- Custom scrollbars
- Hover effects and transitions

## Browser Support

- Chrome (latest)
- Firefox (latest)
- Safari (latest)
- Edge (latest)
