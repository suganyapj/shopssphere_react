import { useEffect, useState } from "react";
import api from "../services/api";
import "./OrderHistory.css";

function OrderHistory() {
  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [downloadingOrderId, setDownloadingOrderId] = useState(null);
  const [cancellingOrderId, setCancellingOrderId] = useState(null);

  useEffect(() => {
    async function fetchOrders() {
      try {
        const response = await api.get("/orders");
        setOrders(response.data.orders || []);
      } catch (err) {
        console.error("Unable to fetch orders:", err);
        setError("Unable to load your orders. Please try again.");
      } finally {
        setLoading(false);
      }
    }

    fetchOrders();
  }, []);

  async function handleDownloadInvoice(orderId) {
    try {
      setDownloadingOrderId(orderId);

      const response = await api.get(`/invoices/${orderId}/pdf`, {
        responseType: "blob",
      });

      const pdfBlob = new Blob([response.data], {
        type: "application/pdf",
      });

      const downloadUrl = window.URL.createObjectURL(pdfBlob);

      const link = document.createElement("a");
      link.href = downloadUrl;
      link.download = `ShopSphere-Invoice-${orderId}.pdf`;

      document.body.appendChild(link);
      link.click();
      link.remove();

      window.setTimeout(() => {
        window.URL.revokeObjectURL(downloadUrl);
      }, 1000);
    } catch (err) {
      console.error("Invoice download failed:", err);
      alert("Unable to download invoice. Please try again.");
    } finally {
      setDownloadingOrderId(null);
    }
  }

 
async function handleCancelOrder(orderId) {
  const confirmed = window.confirm(
    `Are you sure you want to cancel Order #${orderId}?`
  );

  if (!confirmed) return;

  try {
    setCancellingOrderId(orderId);

    await api.put(`/orders/${orderId}/cancel`);

    setOrders((prevOrders) =>
      prevOrders.map((order) =>
        order.id === orderId
          ? { ...order, status: "cancelled" }
          : order
      )
    );

    alert("Order cancelled successfully!");
  } catch (err) {
    console.error("Order cancellation failed:", err);

    const message =
      err.response?.data?.error ||
      "Unable to cancel order. Please try again.";

    alert(message);
  } finally {
    setCancellingOrderId(null);
  }
}
 if (loading) {
    return <div className="orders-message">Loading your orders...</div>;
  }

  if (error) {
    return <div className="orders-message error">{error}</div>;
  }
  return (
    <div className="order-history">
      <div className="orders-heading">
        <div>
          <h2>My Orders</h2>
          <p>Track and manage your purchases</p>
        </div>
        <span className="order-count">{orders.length} Orders</span>
      </div>

      {orders.length === 0 ? (
        <div className="empty-orders">
          <h3>No orders yet!</h3>
          <p>Your shopping journey starts here.</p>
        </div>
      ) : (
        orders.map((order) => (
          <div className="order-card" key={order.id}>
            <div className="order-card-header">
              <div>
                <span className="order-label">ORDER ID</span>
                <h3>#{order.id}</h3>
              </div>

              <div>
                <span className="order-label">ORDER DATE</span>
                <p>{new Date(order.created_at).toLocaleDateString("en-IN")}</p>
              </div>

              <span className={`status-badge ${order.status}`}>
                {order.status}
              </span>
            </div>
            <OrderTracking status={order.status} />

            <div className="order-products">
              {order.items?.map((item) => (
                <div className="order-product" key={item.id}>
                  <img
                    src={item.product?.image || "https://placehold.co/100"}
                    alt={item.product?.name || "Product"}
                  />

                  <div className="product-info">
                    <h4>{item.product?.name || "Product"}</h4>
                    <p>Quantity: {item.quantity}</p>
                    <p>₹{item.price.toLocaleString("en-IN")}</p>
                  </div>

                  <span className="item-total">
                    ₹{(item.price * item.quantity).toLocaleString("en-IN")}
                  </span>
                </div>
              ))}
            </div>

            <div className="order-card-footer">
              <div className="payment-info">
                <p>
                  Payment: <strong>{order.payment_method.toUpperCase()}</strong>
                </p>

                <p>
                  Payment Status:
                  <span className={`payment-badge ${order.payment_status}`}>
                    {order.payment_status}
                  </span>
                </p>
              </div>

              <div className="order-total">
                <span>Total Amount</span>
                <h3>₹{order.total_amount.toLocaleString("en-IN")}</h3>
{["pending", "confirmed"].includes(order.status) &&
  !(order.payment_method === "online" &&
    order.payment_status === "paid") && (
    <button   type="button"
      className="cancel-order-btn"
      onClick={() => handleCancelOrder(order.id)}
      disabled={cancellingOrderId === order.id}
    >
      {cancellingOrderId === order.id
        ? "Cancelling..."
        : "Cancel Order"}
    </button>
  )}
                {order.payment_status === "paid" && (
                  <button
                    className="invoice-download-btn"
                    onClick={() => handleDownloadInvoice(order.id)}
                    disabled={downloadingOrderId === order.id}
                  >
                    {downloadingOrderId === order.id
                      ? "Downloading..."
                      : "Download Invoice PDF"}
                  </button>
                )}
              </div>
            </div>
          </div>
        ))
      )}
    </div>
  );
}

const orderSteps = ["pending", "confirmed", "shipped", "delivered"];

function OrderTracking({ status }) {
  if (status === "cancelled") {
    return (
      <div className="order-tracking cancelled">
        <h4>Order Cancelled</h4>
        <p>This order has been cancelled.</p>
      </div>
    );
  }

  const currentStep = orderSteps.indexOf(status);

  return (
    <div className="order-tracking">
      <h4>Order Tracking</h4>

      <div className="tracking-steps">
        {orderSteps.map((step, index) => (
          <div
            key={step}
            className={`tracking-step ${
              index <= currentStep ? "completed" : ""
            }`}
          >
            <div className="tracking-circle">
              {index <= currentStep ? "✓" : index + 1}
            </div>

            <span>{step.charAt(0).toUpperCase() + step.slice(1)}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

export default OrderHistory;
