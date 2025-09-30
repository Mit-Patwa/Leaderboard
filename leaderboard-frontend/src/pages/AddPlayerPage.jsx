import React, { useState } from 'react';
const apiUrl = import.meta.env.VITE_API_URL;
const inputStyle = {
  width: '100%',
  padding: '0.75rem',
  marginBottom: '1rem',
  fontSize: '16px',
  borderRadius: '4px',
  border: '1px solid #ccc',
};
function AddPlayerPage() {
  const [formData, setFormData] = useState({
    player_id: '',
    score: '',
    leaderboardType: '',
  });

  function handleChange(e) {
    setFormData({ ...formData, [e.target.name]: e.target.value });
  }

  function handleSubmit(e) {
    e.preventDefault();

    const payload = {
      player_id: parseInt(formData.player_id, 10),
      score: parseInt(formData.score, 10),
    };

    fetch(`${apiUrl}/leaderboard/${formData.leaderboardType}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json',
                'Authorization':`Bearer ${localStorage.getItem('token')}`
       },
      body: JSON.stringify(payload),
    })
      .then(res => {
        if (!res.ok) throw new Error('Failed to add player');
        return res.json();
      })
      .then(() => {
        alert('Player added successfully!');
        setFormData({ player_id: '', score: '', leaderboardType: '' });
      })
      .catch(err => console.error('Submit error:', err));
  }

  return (
  <form
    onSubmit={handleSubmit}
    style={{
      maxWidth: '400px',
      margin: '2rem auto',
      padding: '2rem',
      border: '1px solid #ccc',
      borderRadius: '8px',
      backgroundColor: '#f9f9f9',
      boxShadow: '0 4px 8px rgba(0, 0, 0, 0.1)',
      fontFamily: 'Arial, sans-serif',
    }}
  >
    <h2 style={{ textAlign: 'center', marginBottom: '1.5rem' }}>Add New Player</h2>

    <input
      name="player_id"
      type="number"
      placeholder="Player ID"
      value={formData.player_id}
      onChange={handleChange}
      required
      style={inputStyle}
    />

    <input
      name="score"
      type="number"
      placeholder="Score"
      value={formData.score}
      onChange={handleChange}
      required
      style={inputStyle}
    />

    <select
      name="leaderboardType"
      value={formData.leaderboardType}
      onChange={handleChange}
      required
      style={inputStyle}
    >
      <option value="">Select Leaderboard</option>
      <option value="cricket">Cricket</option>
      <option value="ipl">IPL</option>
      <option value="bbl">BBL</option>
      <option value="soccer">Soccer</option>
    </select>

    <button
      type="submit"
      style={{
        width: '100%',
        padding: '0.75rem',
        backgroundColor: '#007BFF',
        color: 'white',
        border: 'none',
        borderRadius: '4px',
        fontSize: '16px',
        cursor: 'pointer',
        marginTop: '1rem',
      }}
    >
      Add Player
    </button>
  </form>
);
}

export default AddPlayerPage;
