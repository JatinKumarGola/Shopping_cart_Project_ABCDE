import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add token to requests if available
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

export const login = async (username, password) => {
  const response = await api.post('/users/login', { username, password });
  return response.data;
};

export const register = async (username, password) => {
  const response = await api.post('/users', { username, password });
  return response.data;
};

export const getItems = async () => {
  const response = await api.get('/items');
  return response.data;
};

export const addToCart = async (itemIds) => {
  const response = await api.post('/carts', { item_ids: itemIds });
  return response.data;
};

export const getUserCart = async () => {
  const response = await api.get('/carts/user');
  return response.data;
};

export const createOrder = async (cartId) => {
  const response = await api.post('/orders', { cart_id: cartId });
  return response.data;
};

export const getUserOrders = async () => {
  const response = await api.get('/orders/user');
  return response.data;
};

export default api;



