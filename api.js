// Use the current hostname (works for both localhost and mobile)
const API_URL = `http://${window.location.hostname}:8076`;

export const uploadFile = async (file, password, expiry) => {
  const formData = new FormData();
  formData.append('file', file);
  formData.append('password', password);
  formData.append('expiry', expiry);

  const response = await fetch(`${API_URL}/upload`, {
    method: 'POST',
    body: formData
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(error);
  }

  return response.json();
};

export const downloadFile = async (id) => {
  return fetch(`${API_URL}/download/${id}`);
};

export const verifyPassword = async (id, password) => {
  const response = await fetch(`${API_URL}/verify/${id}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/x-www-form-urlencoded',
    },
    body: new URLSearchParams({ password })
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(error);
  }

  return response;
};