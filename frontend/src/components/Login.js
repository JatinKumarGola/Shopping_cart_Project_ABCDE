import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { login, register } from '../services/api';
import './Login.css';

const Login = () => {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const [isSignup, setIsSignup] = useState(false);
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);

    try {
      if (isSignup) {
        // Register new user
        await register(username, password);
        window.alert('Account created successfully! Please login.');
        setIsSignup(false);
        setPassword('');
      } else {
        // Login existing user
        const response = await login(username, password);
        localStorage.setItem('token', response.token);
        localStorage.setItem('userId', response.user_id);
        navigate('/items');
      }
    } catch (error) {
      const errorMessage = error.response?.data?.error || 
        (isSignup ? 'Failed to create account. Username may already exist.' : 'Invalid username/password');
      window.alert(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="login-container">
      <div className="login-card">
        <h1>Shopping Cart</h1>
        <h2>{isSignup ? 'Sign Up' : 'Login'}</h2>
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="username">Username</label>
            <input
              type="text"
              id="username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              required
              placeholder="Enter your username"
            />
          </div>
          <div className="form-group">
            <label htmlFor="password">Password</label>
            <input
              type="password"
              id="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              placeholder="Enter your password"
            />
          </div>
          <button type="submit" disabled={loading} className="login-button">
            {loading ? (isSignup ? 'Creating account...' : 'Logging in...') : (isSignup ? 'Sign Up' : 'Login')}
          </button>
        </form>
        <div className="toggle-link">
          {isSignup ? (
            <p>
              Already have an account?{' '}
              <span onClick={() => setIsSignup(false)} className="link-text">
                Login
              </span>
            </p>
          ) : (
            <p>
              Don't have an account?{' '}
              <span onClick={() => setIsSignup(true)} className="link-text">
                Sign Up
              </span>
            </p>
          )}
        </div>
      </div>
    </div>
  );
};

export default Login;



