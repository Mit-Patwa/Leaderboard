import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import bcrypt from 'bcryptjs';
const apiUrl = import.meta.env.VITE_API_URL;
function SignupPage() {
  const [formData, setFormData] = useState({ username: '', password: '' });
  const [error, setError] = useState('');
  const navigate = useNavigate();

  function handleChange(e) {
    setFormData({ ...formData, [e.target.name]: e.target.value });
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setError('');

    try {
        const res = await fetch(`${apiUrl}/signup`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(formData),
      });

      const data = await res.json();

      if (!res.ok) {
        throw new Error(data.error || 'Signup failed');
      }

      alert(data.message || 'Account created successfully!');
      navigate('/'); // ✅ Redirect after success
    } catch (err) {
      setError(err.message);
    }
  }

  return (
    <div style={{
      display: 'flex', justifyContent: 'center', alignItems: 'center', height: '100vh',
      fontFamily: 'Arial, sans-serif'
    }}>
      <form onSubmit={handleSubmit} style={{
        display: 'flex', flexDirection: 'column', padding: '2rem',
        border: '1px solid #ccc', borderRadius: '8px', width: '300px'
      }}>
        <h2>Sign Up</h2>
        <input
          type="text"
          name="username"
          placeholder="Username"
          value={formData.username}
          onChange={handleChange}
          required
          style={{ marginBottom: '1rem', padding: '8px' }}
        />
        <input
          type="password"
          name="password"
          placeholder="Password"
          value={formData.password}
          onChange={handleChange}
          required
          style={{ marginBottom: '1rem', padding: '8px' }}
        />
        <button type="submit" style={{ padding: '10px',backgroundColor:'green', cursor: 'pointer' }}>Sign Up</button>
        {error && <p style={{ color: 'red', marginTop: '1rem' }}>{error}</p>}
        
      </form>
    </div>
  );
}

export default SignupPage;
