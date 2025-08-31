import React, { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { verifyPassword, downloadFile } from '../services/api';

function DownloadPage() {
  const { id } = useParams();
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [requiresPassword, setRequiresPassword] = useState(false);
  const [isVerifying, setIsVerifying] = useState(false);

  useEffect(() => {
    const checkFile = async () => {
      try {
        const response = await downloadFile(id);
        
        if (response.status === 401) {
          setRequiresPassword(true);
          return;
        }
        
        if (!response.ok) {
          throw new Error(await response.text() || 'File not found');
        }
        
        // Get filename from Content-Disposition header
        const contentDisposition = response.headers.get('Content-Disposition');
        let filename = 'download';
        if (contentDisposition) {
          const match = contentDisposition.match(/filename="(.+)"/);
          if (match) {
            // Decode URI component in case of encoded characters
            filename = decodeURIComponent(match[1]);
          }
        }
        
        // Create download
        const blob = await response.blob();
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = filename;
        document.body.appendChild(a);
        a.click();
        a.remove();
        window.URL.revokeObjectURL(url);
        
      } catch (err) {
        setError(err.message || 'Failed to download file');
      }
    };

    checkFile();
  }, [id]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setIsVerifying(true);
    setError('');
    
    try {
      const response = await verifyPassword(id, password);
      
      if (!response.ok) {
        throw new Error(await response.text() || 'Verification failed');
      }
      
      // Get filename from Content-Disposition header
      const contentDisposition = response.headers.get('Content-Disposition');
      let filename = 'download';
      if (contentDisposition) {
        const match = contentDisposition.match(/filename="(.+)"/);
        if (match) {
          filename = decodeURIComponent(match[1]);
        }
      }
      
      const blob = await response.blob();
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = filename;
      document.body.appendChild(a);
      a.click();
      a.remove();
      window.URL.revokeObjectURL(url);
      
    } catch (err) {
      setError(err.message || 'Invalid password or file expired');
    } finally {
      setIsVerifying(false);
    }
  };

  return (
    <div className="container">
      {requiresPassword ? (
        <div className="password-form">
          <h2>Password Required</h2>
          <form onSubmit={handleSubmit}>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Enter file password"
              required
            />
            <button type="submit" disabled={isVerifying}>
              {isVerifying ? 'Verifying...' : 'Download'}
            </button>
            {error && <p className="error">{error}</p>}
          </form>
        </div>
      ) : error ? (
        <div className="error-message">
          <h2>Error</h2>
          <p>{error}</p>
          <p>Possible reasons:</p>
          <ul>
            <li>File has expired</li>
            <li>Invalid file ID</li>
            <li>File has been deleted</li>
          </ul>
        </div>
      ) : (
        <div className="loading">
          <p>Preparing download...</p>
          <div className="spinner"></div>
        </div>
      )}
    </div>
  );
}

export default DownloadPage;