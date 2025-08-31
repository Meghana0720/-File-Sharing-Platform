import React from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import UploadForm from './components/UploadForm';
import DownloadPage from './components/DownloadPage';
import './index.css';

function App() {
  return (
    <Router>
      <div className="app-container">
        {/* Simple header to verify rendering */}
        <header style={{ backgroundColor: '#3498db', color: 'white', padding: '10px', textAlign: 'center' }}>
          Secure File Sharing Platform
        </header>
        
        <Routes>
          <Route path="/" element={<UploadForm />} />
          <Route path="/download/:id" element={<DownloadPage />} />
        </Routes>
        
        <footer style={{ marginTop: '20px', textAlign: 'center', padding: '10px' }}>
          © 2023 File Sharing App
        </footer>
      </div>
    </Router>
  );
}

export default App;