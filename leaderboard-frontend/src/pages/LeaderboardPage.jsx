import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
const apiUrl = import.meta.env.VITE_API_URL;
function LeaderboardPage() {
  const { type } = useParams();
  const [players, setPlayers] = useState([]);
  const [view, setView] = useState("full");
  const [count, setCount] = useState(5); // default top/bottom count

  useEffect(() => {
    if (!type) return;

    let url = `${apiUrl}/leaderboard/${type}`;

    if (view === "top") {
      url += `/top/${count}`;
    } else if (view === "bottom") {
      url += `/bottom/${count}`;
    }

    fetch(url, {
      headers: {
        'Authorization': `Bearer ${localStorage.getItem('token')}`,
      },
    })
      .then(res => res.json())
      .then(data => setPlayers(Array.isArray(data) ? data : []))
      .catch(err => {
        console.error('Fetch error:', err);
        setPlayers([]);
      });
  }, [type, view, count]);

  function deletePlayer(id) {
    fetch(`${apiUrl}/leaderboard/${type}/${id}`, {
      method: 'DELETE',
      headers: {
        'Authorization': `Bearer ${localStorage.getItem('token')}`,
      },
    })

      .then(() => {
        setPlayers(prev => prev.filter(p => p.player_id !== id));
      })
      .catch(err => console.error('Delete error:', err));
  }

  return (
    <div
      style={{
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'center',
        alignItems: 'center',
        minHeight: '100vh',
        padding: '1rem',
        fontFamily: 'Arial, sans-serif',
      }}
    >
      <h1 style={{ marginBottom: '1.5rem' }}>
        {type ? type.toUpperCase() : 'Leaderboard'}
      </h1>

      <div style={{ marginBottom: "1.5rem" }}>
        <button
  onClick={() => setView("full")}
  style={{
    padding: '10px 20px',
    fontSize: '16px',
    backgroundColor: '#4CAF50',
    color: 'white',
    border: 'none',
    borderRadius: '4px',
    cursor: 'pointer',
    marginRight: '0.5rem',
  }}
>
  Full
</button>

<button
  onClick={() => setView("top")}
  style={{
    padding: '10px 20px',
    fontSize: '16px',
    backgroundColor: '#2196F3',
    color: 'white',
    border: 'none',
    borderRadius: '4px',
    cursor: 'pointer',
    marginRight: '0.5rem',
  }}
>
  TopX
</button>

<button
  onClick={() => setView("bottom")}
  style={{
    padding: '10px 20px',
    fontSize: '16px',
    backgroundColor: '#f44336',
    color: 'white',
    border: 'none',
    borderRadius: '4px',
    cursor: 'pointer',
  }}
>
  BottomX
</button>

        {(view === "top" || view === "bottom") && (
          <input
            type="number"
            value={count}
            onChange={e => setCount(Number(e.target.value))}
            placeholder="How many?"
            style={{ marginLeft: "0.5rem", width: "60px", padding: '4px' }}
          />
        )}
      </div>

      {(!players || players.length === 0) ? (
        <p>No players found.</p>
      ) : (
        <table
          style={{
            borderCollapse: 'collapse',
            minWidth: '400px',
            textAlign: 'center',
            boxShadow: '0 0 10px rgba(0,0,0,0.1)',
          }}
        >
          <thead>
            <tr>
              <th style={{ border: '1px solid #ccc', padding: '10px' }}>Rank</th>
              <th style={{ border: '1px solid #ccc', padding: '10px' }}>Player ID</th>
              <th style={{ border: '1px solid #ccc', padding: '10px' }}>Score</th>
              <th style={{ border: '1px solid #ccc', padding: '10px' }}>Actions</th>
            </tr>
          </thead>
          <tbody>
            {players.map(player => (
              <tr key={player.player_id} style={{ borderBottom: '1px solid #ddd' }}>
                <td style={{ border: '1px solid #ccc', padding: '8px' }}>{player.rank}</td>
                <td style={{ border: '1px solid #ccc', padding: '8px' }}>{player.player_id}</td>
                <td style={{ border: '1px solid #ccc', padding: '8px' }}>{player.score}</td>
                <td style={{ border: '1px solid #ccc', padding: '8px' }}>
                  <button
                    onClick={() => deletePlayer(player.player_id)}
                    style={{
                      backgroundColor: '#d9534f',
                      color: 'white',
                      border: 'none',
                      padding: '6px 12px',
                      cursor: 'pointer',
                      borderRadius: '4px',
                    }}
                  >
                    Delete
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}

export default LeaderboardPage;
