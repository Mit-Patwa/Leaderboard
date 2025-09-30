import { Routes, Route, Navigate, BrowserRouter } from 'react-router-dom';
import Navbar from './components/Navbar';
import HomePage from './pages/HomePage';
import LeaderboardPage from './pages/LeaderboardPage';
import AddPlayerPage from './pages/AddPlayerPage';
import LoginPage from './pages/LoginPage'; 
import { Outlet } from 'react-router-dom';
import SignupPage from './pages/SignupPage';
//AuthenticatedLayout to add navbar to authorized paths
function AuthenticatedLayout() {
  return (
    <div>
      <div style={{
        position: 'fixed',
        top: 0,
        left: 0,
        right: 0,
        zIndex: 1000,
      }}>
        <Navbar />
      </div>

      {/* Page Content with padding to avoid overlapping with navbar */}
      <div style={{ paddingTop: '70px', margin: '80px' }}>
        <Outlet />
      </div>
    </div>
  );
}

// Wrapper to protect routes
function RequireAuth({ children }) {
  const token = localStorage.getItem('token');
  return token ? children : <Navigate to="/" replace />;
}

function App() {
  return (
    <>
      <Routes>
        <Route path="/" element={<LoginPage />} />
        <Route path="/signup" element={<SignupPage />} />
        <Route element={<AuthenticatedLayout />}>
          <Route path = "/home" element = {<RequireAuth><HomePage /> </RequireAuth>} />
          <Route path="/leaderboard/:type" element={<RequireAuth><AuthenticatedLayout/><LeaderboardPage /></RequireAuth>}/>
          <Route path="/add-player" element={<RequireAuth><AddPlayerPage /></RequireAuth>}/>
        </Route>
      </Routes>
    </>
  );
}
export default App;
