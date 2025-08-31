import React, { useState } from 'react';
import { uploadFile } from '../services/api';

function UploadForm() {
  const [file, setFile] = useState(null);
  const [password, setPassword] = useState('');
  const [expiry, setExpiry] = useState('');
  const [link, setLink] = useState('');
  const [error, setError] = useState('');
  const [isUploading, setIsUploading] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setIsUploading(true);
    setError('');
    
    if (!file) {
      setError('Please select a file');
      setIsUploading(false);
      return;
    }

    try {
      let expiryTime;
      if (expiry) {
        // Convert to RFC3339 format (YYYY-MM-DDTHH:mm:ssZ)
        const date = new Date(expiry);
        expiryTime = date.toISOString().replace(/\.\d+Z$/, 'Z');
      } else {
        // Default to 24 hours from now
        const defaultExpiry = new Date(Date.now() + 86400000);
        expiryTime = defaultExpiry.toISOString().replace(/\.\d+Z$/, 'Z');
      }

      console.log('Sending expiry:', expiryTime);  // For debugging
      
      const data = await uploadFile(file, password, expiryTime);
      setLink(`${window.location.origin}/download/${data.id}`);
    } catch (err) {
      setError(err.message || 'Upload failed');
    } finally {
      setIsUploading(false);
    }
  };

  const copyToClipboard = () => {
    navigator.clipboard.writeText(link);
    alert('Link copied to clipboard!');
  };

  return (
    <div className="container">
      <h1>Secure File Sharing</h1>
      <form onSubmit={handleSubmit} className="upload-form">
        <div className="form-group">
          <label>Select File:</label>
          <input 
            type="file" 
            onChange={(e) => setFile(e.target.files[0])} 
            required 
          />
        </div>
        
        <div className="form-group">
          <label>Password (optional):</label>
          <input 
            type="password" 
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="Set access password"
          />
        </div>
        
        <div className="form-group">
          <label>Expiry Date:</label>
          <input 
            type="datetime-local" 
            value={expiry}
            onChange={(e) => setExpiry(e.target.value)}
            min={new Date().toISOString().slice(0, 16)}
          />
        </div>
        
        <button type="submit" disabled={isUploading}>
          {isUploading ? 'Uploading...' : 'Upload'}
        </button>
        
        {error && <p className="error">{error}</p>}
        
        {link && (
          <div className="result">
            <p>Share this link:</p>
            <a href={link} target="_blank" rel="noopener noreferrer">{link}</a>
            <button 
              type="button"
              onClick={copyToClipboard}
              className="copy-btn"
            >
              Copy Link
            </button>
          </div>
        )}
      </form>
    </div>
  );
}

export default UploadForm;