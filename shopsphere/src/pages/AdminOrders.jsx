
import { useEffect, useState } from "react";
import { Navigate } from "react-router-dom";
import api from "../services/api";
import { useAuth } from "../context/AuthContext";
import "./AdminOrders.css";

function AdminOrders() {
  const { user, isAuthenticated } = useAuth();

  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [updatingOrderId, setUpdatingOrderId] = useState(null);
  const [collectingOrderId, setCollectingOrderId] = useState(null);

  useEffect(() => {
    async function fetchOrders() {
      try {
        const response = await api.get("/admin/orders");
        setOrders(response.data.orders || []);
      } catch (err) {
        console.error("Failed to fetch orders:", err);
        setError("Unable to load customer orders.");
      } finally {
        setLoading(false);
      }
    }

    if (isAuthenticated && user?.role === "admin") {
      fetchOrders();
    }
  }, [isAuthenticated, user]);

  async function handleStatusUpdate(orderId, status) {
    try {
      setUpdatingOrderId(orderId);

      await api.put(`/admin/orders/${orderId}/status`, { status });

      setOrders((previousOrders) =>
        previousOrders.map((order) =>
          order.id === orderId ? { ...order, status } : order
        )
      );
    } catch (err) {
      console.error("Status update failed:", err);
      alert(err.response?.data?.error || "Unable to update order status.");
    } finally {
      setUpdatingOrderId(null);
    }
  }

  async function handleCollectCOD(orderId) {
    const confirmed = window.confirm(
      `Confirm COD payment collection for Order #${orderId}?`
    );

    if (!confirmed) return;

    try {
      setCollectingOrderId(orderId);

      await api.post(`/admin/orders/${orderId}/collect-cod`);

      setOrders((previousOrders) =>
        previousOrders.map((order) =>
          order.id === orderId
            ? { ...order, payment_status: "paid" }
            : order
        )
      );

      alert("COD payment collected successfully!");
    } catch (err) {
      console.error("COD collection failed:", err);
      alert(err.response?.data?.error || "Unable to collect COD payment.");
    } finally {
      setCollectingOrderId(null);
    }
  }

  if (!isAuthenticated || user?.role !== "admin") {
    return <Navigate to="/login" replace />;
  }

  if (loading) return <h2>Loading customer orders...</h2>;
  if (error) return <p>{error}</p>;

  const paidOrders = orders.filter(
    (order) => order.payment_status === "paid"
  ).length;

  const pendingOrders = orders.filter(
    (order) => order.status === "pending"
  ).length;

  const deliveredOrders = orders.filter(
    (order) => order.status === "delivered"
  ).length;

  return (
    <div className="admin-orders">
      <div className="admin-heading">
        <div>
          <h2>Admin Dashboard</h2>
          <p>Manage and monitor customer orders</p>
        </div>
      </div>

      <div className="admin-summary">
        <div className="summary-card">
          <span>Total Orders</span>
          <h3>{orders.length}</h3>
        </div>

        <div className="summary-card">
          <span>Pending Orders</span>
          <h3>{pendingOrders}</h3>
        </div>

        <div className="summary-card">
          <span>Delivered Orders</span>
          <h3>{deliveredOrders}</h3>
        </div>

        <div className="summary-card">
          <span>Paid Orders</span>
          <h3>{paidOrders}</h3>
        </div>
      </div>

      <h3 className="orders-section-title">Customer Orders</h3>

      {orders.length === 0 ? (
        <p>No customer orders found.</p>
      ) : (
        <div className="admin-orders-list">
          {orders.map((order) => (
            <div className="admin-order-card" key={order.id}>
              <div className="admin-order-header">
                <h3>Order #{order.id}</h3>
                <span className={`admin-status ${order.status}`}>
                  {order.status}
                </span>
              </div>

              <div className="admin-order-info">
                <p><strong>Customer ID:</strong> {order.user_id}</p>

                <p>
                  <strong>Date:</strong>{" "}
                  {new Date(order.created_at).toLocaleDateString("en-IN")}
                </p>

                <p>
                  <strong>Amount:</strong>{" "}
                  ₹{order.total_amount.toLocaleString("en-IN")}
                </p>

                <p>
                  <strong>Payment:</strong>{" "}
                  {order.payment_method?.toUpperCase()}
                </p>

                <p>
                  <strong>Payment Status:</strong>{" "}
                  <span className={`payment-status ${order.payment_status}`}>
                    {order.payment_status}
                  </span>
                </p>
              </div>

              <div className="admin-order-actions">
                <div>
                  <label>Update Order Status</label>

                  <select
                    value={order.status}
                    disabled={
                      updatingOrderId === order.id ||
                      ["delivered", "cancelled"].includes(order.status)
                    }
                    onChange={(e) =>
                      handleStatusUpdate(order.id, e.target.value)
                    }
                  >
                    <option value={order.status}>{order.status}</option>

                    {order.status === "pending" && (
                      <option value="confirmed">Confirmed</option>
                    )}

                    {order.status === "confirmed" && (
                      <option value="shipped">Shipped</option>
                    )}

                    {order.status === "shipped" && (
                      <option value="delivered">Delivered</option>
                    )}
                  </select>

                  {updatingOrderId === order.id && (
                    <span> Updating...</span>
                  )}
                </div>

                {order.payment_method === "cod" &&
                  order.payment_status === "unpaid" &&
                  order.status === "delivered" && (
                    <button
                      className="collect-cod-btn"
                      disabled={collectingOrderId === order.id}
                      onClick={() => handleCollectCOD(order.id)}
                    >
                      {collectingOrderId === order.id
                        ? "Processing..."
                        : "Collect COD Payment"}
                    </button>
                  )}
              </div>

              <div className="admin-products">
                <h4>Products</h4>

                {order.items?.map((item) => (
                  <div className="admin-order-product" key={item.id}>
                    <strong>
                      {item.product?.name || `Product #${item.product_id}`}
                    </strong>

                    <span>Qty: {item.quantity}</span>

                    <span>
                      ₹{item.price.toLocaleString("en-IN")}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export default AdminOrders;
