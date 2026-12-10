
import { useLocation, useNavigate } from "react-router-dom";
import { useEffect, useState } from "react";
import api from "../services/api";

function OrderSuccess() {
  const location = useLocation();
  const navigate = useNavigate();

  const order = location.state?.order;

  const [actualPaymentMethod, setActualPaymentMethod] = useState(
    order?.paymentMethod || "ONLINE PAYMENT",
  );

  const [downloading, setDownloading] = useState(false);

useEffect(() => {
  if (!order?.orderId) return;

  // COD orders don't need a Razorpay API request.
  if (order.paymentMethod?.toLowerCase() === "cod") {
    return;
  }

  async function fetchPaymentMethod() {
    try {
      const response = await api.get(`/payments/${order.orderId}`);
      setActualPaymentMethod(response.data.method);
    } catch (error) {
      console.error("Unable to fetch payment method:", error);
    }
  }

  fetchPaymentMethod();
}, [order?.orderId, order?.paymentMethod]);


  async function handleDownloadInvoice() {
    try {
      setDownloading(true);

      const response = await api.get(
        `/invoices/${order.orderId}/pdf`,
        {
          responseType: "blob",
        },
      );

      const pdfBlob = new Blob([response.data], {
        type: "application/pdf",
      });

      const downloadUrl = window.URL.createObjectURL(pdfBlob);

      const link = document.createElement("a");
      link.href = downloadUrl;
      link.download = `ShopSphere-Invoice-${order.orderId}.pdf`;

      document.body.appendChild(link);
      link.click();
      link.remove();

      window.URL.revokeObjectURL(downloadUrl);
    } catch (error) {
      console.error("Invoice download failed:", error);
      alert("Unable to download invoice. Please try again.");
    } finally {
      setDownloading(false);
    }
  }

  if (!order) {
    return (
      <section className="order-success">
        <h2>No order details found</h2>
        <button onClick={() => navigate("/")}>Back to Shopping</button>
      </section>
    );
  }

  return (
    <section className="order-success">
      <div className="success-card">
        <div className="success-icon">✓</div>

        <h1>Order Placed Successfully!</h1>

        <p>Thank you for shopping with ShopSphere.</p>

        <div className="order-info">
          <p>
            <strong>Order ID:</strong> {order.orderId}
          </p>

          <p>
            <strong>Order Date:</strong> {order.orderDate}
          </p>

          <p>
            <strong>Payment Method:</strong>{" "}
            {actualPaymentMethod.replace("_", " ").toUpperCase()}
          </p>

          <p>
            <strong>Total Items:</strong> {order.totalItems}
          </p>

          <p>
            <strong>Total Amount:</strong> ₹
            {order.totalAmount.toLocaleString("en-IN")}
          </p>
        </div>

        <div className="delivery-info">
          <h3>Delivery Address</h3>

          <p>{order.address.fullName}</p>
          <p>
            {order.address.house}, {order.address.street}
          </p>
          <p>
            {order.address.city}, {order.address.state} -{" "}
            {order.address.pinCode}
          </p>
          <p>Phone: {order.address.phone}</p>
        </div>

        <div className="ordered-products">
          <h3>Ordered Products</h3>

          {order.items.map((item) => (
            <div className="ordered-product" key={item.id}>
              <span>
                {item.name} × {item.quantity}
              </span>

              <strong>
                ₹{(item.price * item.quantity).toLocaleString("en-IN")}
              </strong>
            </div>
          ))}
        </div>

        <button
          className="continue-shopping-btn"
          onClick={handleDownloadInvoice}
          disabled={downloading}
        >
          {downloading ? "Downloading..." : "Download Invoice PDF"}
        </button>

        <button
          className="continue-shopping-btn"
          onClick={() => navigate("/")}
        >
          Continue Shopping
        </button>
      </div>
    </section>
  );
}

export default OrderSuccess;
