import Hero from "../components/Hero";
import Categories from "../components/Categories";
import ProductList from "../components/ProductList";

function Home({
  filteredProducts,
  categories,
  selectedCategory,
  setSelectedCategory,
  wishlist,
  addToCart,
  toggleWishlist,
  setSearch,
   currentPage,
  totalPages,
  setCurrentPage,
}) {
  return (
    <>
      <Hero />

      <Categories
        categories={categories}
        selectedCategory={selectedCategory}
        setSelectedCategory={setSelectedCategory}
      />

      <ProductList
        filteredProducts={filteredProducts}
        categories={categories}
        selectedCategory={selectedCategory}
        setSelectedCategory={setSelectedCategory}
        wishlist={wishlist}
        addToCart={addToCart}
        toggleWishlist={toggleWishlist}
        setSearch={setSearch}
      />
      {totalPages > 1 && (
   <div className="pagination">
    <button
      className="pagination-btn"
      onClick={() => setCurrentPage(currentPage - 1)}
      disabled={currentPage === 1}
    >
      Previous
    </button>

    <span className="pagination-info">
      Page {currentPage} of {totalPages}
    </span>

    <button
      className="pagination-btn"
      onClick={() => setCurrentPage(currentPage + 1)}
      disabled={currentPage === totalPages}
    >
      Next
    </button>
  </div>
)}
    
    
    </>
  );
}

export default Home;