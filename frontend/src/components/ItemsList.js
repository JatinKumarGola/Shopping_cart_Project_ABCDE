import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { toast } from 'react-toastify';
import { getItems, addToCart, getUserCart, createOrder, getUserOrders } from '../services/api';
import './ItemsList.css';

const ItemsList = () => {
  const [items, setItems] = useState([]);
  const [cart, setCart] = useState(null);
  const [loading, setLoading] = useState(true);
  const navigate = useNavigate();

  useEffect(() => {
    const token = localStorage.getItem('token');
    if (!token) {
      navigate('/login');
      return;
    }
    loadItems();
    loadCart();
  }, [navigate]);

  const loadItems = async () => {
    try {
      const data = await getItems();
      console.log('Loaded items:', data);
      console.log('Items array length:', Array.isArray(data) ? data.length : 'not an array');
      if (Array.isArray(data) && data.length > 0) {
        console.log('First item:', data[0]);
        console.log('First item ID:', data[0].id, 'Type:', typeof data[0].id);
      }
      setItems(data);
    } catch (error) {
      console.error('Failed to load items:', error);
      toast.error('Failed to load items');
    } finally {
      setLoading(false);
    }
  };

  const loadCart = async () => {
    try {
      const data = await getUserCart();
      setCart(data);
    } catch (error) {
      // Cart might not exist yet, which is fine
      if (error.response?.status !== 404) {
        console.error('Failed to load cart:', error);
      }
    }
  };

  const handleAddToCart = async (itemId, e) => {
    if (e) {
      e.preventDefault();
      e.stopPropagation();
    }
    
    // Validate itemId
    if (!itemId || itemId === 0) {
      console.error('Invalid item ID:', itemId);
      toast.error('Invalid item ID');
      return;
    }
    
    try {
      // Ensure itemId is a number
      const numericItemId = typeof itemId === 'string' ? parseInt(itemId, 10) : Number(itemId);
      
      if (isNaN(numericItemId) || numericItemId <= 0) {
        console.error('Invalid numeric item ID:', numericItemId);
        toast.error('Invalid item ID');
        return;
      }
      
      // Get current item IDs from cart (handle null/undefined cases)
      // Filter out any invalid IDs (0, null, undefined, NaN)
      const currentItemIds = (cart && cart.cart_items && Array.isArray(cart.cart_items)) 
        ? cart.cart_items
            .map(ci => Number(ci.item_id))
            .filter(id => !isNaN(id) && id > 0)
        : [];
      
      console.log('Current cart item IDs:', currentItemIds);
      console.log('Adding item ID:', numericItemId);
      
      // Only add if item is not already in cart
      if (!currentItemIds.includes(numericItemId)) {
        // Send all items including the new one (backend will handle duplicates)
        const allItemIds = [...currentItemIds, numericItemId].filter(id => id > 0);
        console.log('Sending to backend, item IDs:', allItemIds);
        
        const updatedCart = await addToCart(allItemIds);
        setCart(updatedCart);
        toast.success('Item added to cart!');
        // Reload cart to get latest data
        await loadCart();
      } else {
        toast.info('Item is already in your cart');
      }
    } catch (error) {
      console.error('Failed to add to cart:', error);
      console.error('Error response:', error.response?.data);
      console.error('Item ID that failed:', itemId);
      const errorMessage = error.response?.data?.error || error.message || 'Failed to add item to cart';
      const itemIdInfo = error.response?.data?.item_id ? ` (Item ID: ${error.response.data.item_id})` : '';
      toast.error(errorMessage + itemIdInfo);
    }
  };

  const handleCheckout = async () => {
    if (!cart || !cart.cart_items || cart.cart_items.length === 0) {
      toast.error('Cart is empty');
      return;
    }

    try {
      await createOrder(cart.id);
      setCart(null);
      toast.success('Order successful!');
      loadItems();
    } catch (error) {
      console.error('Failed to create order:', error);
      toast.error('Failed to create order');
    }
  };

  const handleViewCart = async () => {
    try {
      const cartData = await getUserCart();
      if (!cartData.cart_items || cartData.cart_items.length === 0) {
        window.alert('Cart is empty');
        return;
      }
      
      const cartInfo = cartData.cart_items.map(ci => 
        `Cart ID: ${cartData.id}, Item ID: ${ci.item_id}`
      ).join('\n');
      window.alert(cartInfo);
    } catch (error) {
      if (error.response?.status === 404) {
        window.alert('Cart is empty');
      } else {
        window.alert('Failed to load cart');
      }
    }
  };

  const handleViewOrderHistory = async () => {
    try {
      const orders = await getUserOrders();
      if (!orders || orders.length === 0) {
        window.alert('No orders found');
        return;
      }
      
      const orderIds = orders.map(order => `Order ID: ${order.id}`).join('\n');
      window.alert(orderIds);
    } catch (error) {
      console.error('Failed to load orders:', error);
      window.alert('Failed to load order history');
    }
  };

  if (loading) {
    return <div className="loading">Loading items...</div>;
  }

  return (
    <div className="items-container">
      <div className="header">
        <h1>Shopping Cart</h1>
        <div className="header-buttons">
          <button onClick={handleViewCart} className="header-btn cart-btn">
            Cart
          </button>
          <button onClick={handleViewOrderHistory} className="header-btn order-btn">
            Order History
          </button>
          <button onClick={handleCheckout} className="header-btn checkout-btn">
            Checkout
          </button>
        </div>
      </div>

      <div className="items-grid">
        {items.length === 0 ? (
          <div className="no-items">No items available</div>
        ) : (
          items.map((item, index) => {
            // Use index as fallback key if id is invalid
            const itemKey = item.id && item.id > 0 ? item.id : `item-${index}`;
            const itemId = item.id && item.id > 0 ? item.id : null;
            
            return (
              <div key={itemKey} className="item-card">
                <div className="item-info">
                  <h3>{item.name}</h3>
                  {item.description && <p className="item-description">{item.description}</p>}
                  <p className="item-price">${item.price.toFixed(2)}</p>
                </div>
                {itemId ? (
                  <button 
                    className="add-to-cart-btn" 
                    onClick={(e) => {
                      console.log('Button clicked for item:', itemId, 'Item object:', item);
                      handleAddToCart(itemId, e);
                    }}
                  >
                    Add to Cart
                  </button>
                ) : (
                  <button className="add-to-cart-btn" disabled>
                    Invalid Item
                  </button>
                )}
              </div>
            );
          })
        )}
      </div>
    </div>
  );
};

export default ItemsList;



