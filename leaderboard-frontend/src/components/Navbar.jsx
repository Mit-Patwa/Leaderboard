import { Link, useNavigate } from 'react-router-dom';
import { useState } from 'react';

function Navbar() {
  const [searchTerm, setSearchTerm] = useState('');
  const navigate = useNavigate();

  const handleSearchSubmit = (e) => {
    e.preventDefault();
    if (searchTerm.trim() !== '') {
      navigate(`/leaderboard/${searchTerm.trim().toLowerCase()}`);
      setSearchTerm('');
    }
  };

  return (
    <div
      style={{
        backgroundColor: '#222',
        padding: '20px 10px', // Increased vertical padding for height
        display: 'flex',
        alignItems: 'center',
        flexWrap: 'wrap',
        minHeight: '70px', // Optional: enforce minimum height
      }}
    >
      {/* 🧭 Navigation Links */}
      <Link to="/home" style={navLinkStyle}>Home</Link>
      <Link to="/leaderboard/cricket" style={navLinkStyle}>Cricket</Link>
      <Link to="/leaderboard/ipl" style={navLinkStyle}>IPL</Link>
      <Link to="/leaderboard/bbl" style={navLinkStyle}>BBL</Link>
      <Link to="/leaderboard/soccer" style={navLinkStyle}>Soccer</Link>
      <Link to="/add-player" style={navLinkStyle}>Add Player</Link>
      <Link to="/" style={{ ...navLinkStyle, color: 'red' }}>Logout</Link>

      {/* 🔍 Search Bar */}
      <form onSubmit={handleSearchSubmit} style={{ marginLeft: 'auto', padding: '0px 30px' }}>
        <input
          type="text"
          placeholder="Search leaderboard..."
          value={searchTerm}
          onChange={(e) => setSearchTerm(e.target.value)}
          style={{
            padding: '10px 14px',
            borderRadius: '6px',
            border: '1px solid #ccc',
            fontSize: '16px', // Larger font
          }}
        />
      </form>
    </div>
  );
}

// 🎨 Reusable style for links
const navLinkStyle = {
  padding: '0px 40px',
  color: 'white',
  textDecoration: 'none',
  fontSize: '30px', // Increased font size
};

export default Navbar;
