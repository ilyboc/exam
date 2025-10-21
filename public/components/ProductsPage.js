import { API } from "../services/API.js";
import { ProductItemComponent } from "./ProductItem.js";
import { AddProductForm } from "./AddProductForm.js";

const template = document.createElement('template');
template.innerHTML = `
    <div class="page-layout">
        <side-menu></side-menu>
        <section class="main-content">
            <div id="search-header">
                <section id="filters">
                    <form class="search-form" id="keyword-form" method="GET" action="/products">
                        <div class="autocomplete-container">
                            <input name="keyword" type="text" id="keyword-search" placeholder="Add keyword..." autocomplete="off">
                            <ul id="autocomplete-dropdown" class="autocomplete-dropdown" style="display: none;"></ul>
                        </div>
                        <select name="order" id="order">
                            <option value="rating">Rating</option>
                            <option value="name">Title</option>
                            <option value="price_asc">Price: Low to High</option>
                            <option value="price_desc">Price: High to Low</option>
                        </select>
                        <button type="button" id="add-product-btn" class="btn-add-product">Add</button>
                    </form>
                </section>
            </div>
            <div id="active-keywords"></div>
            <ul id="products-result" class="masonry-grid">
                <animated-loading data-elements="5"
                    data-width="150px" data-height="220px">
                </animated-loading>
            </ul>
            <div id="loading-indicator" style="display: none; text-align: center; padding: 2rem;">
                <p style="color: var(--highlightColor);">Loading more products...</p>
            </div>
        </section>
        <add-product-form id="product-form-modal"></add-product-form>
    </div>
`;

export class ProductsPage extends HTMLElement {

    constructor() {
        super();
        this.currentOffset = 0;
        this.limit = 30;
        this.isLoading = false;
        this.hasMore = true;
        this.products = [];
        this.searchParams = {};
    }

    async loadProducts(append = false) {
        if (this.isLoading || (!append && this.currentOffset > 0)) return;

        this.isLoading = true;
        const loadingIndicator = this.querySelector('#loading-indicator');

        // Show loading indicator when appending
        if (append && loadingIndicator) {
            loadingIndicator.style.display = 'block';
        }
        const urlParams = new URLSearchParams(location.search);
        const q = urlParams.get("q") ?? "";
        const order = urlParams.get("order") ?? "";
        const category = urlParams.get("category") ?? "";

        // Store search params to detect changes
        this.searchParams = { q, order, category };

        const products = await API.searchProducts(q, order, category, this.limit, this.currentOffset);

        const ulProducts = this.querySelector("#products-result");

        if (!append) {
            ulProducts.innerHTML = "";
            this.products = [];
        }

        if (products && products.length > 0) {
            // Create a Set of existing product IDs for fast lookup
            const existingProductIds = new Set(this.products.map(p => p.id));

            // Filter out products that already exist
            const newProducts = products.filter(product => !existingProductIds.has(product.id));

            // Add new products to the products array
            this.products.push(...newProducts);

            // Render only new products to the DOM
            newProducts.forEach(product => {
                const li = document.createElement("li");
                li.appendChild(new ProductItemComponent(product));
                ulProducts.appendChild(li);
            });

            // Check if there are more products to load
            if (products.length < this.limit) {
                this.hasMore = false;
            }

            this.currentOffset += products.length;
        } else {
            if (!append) {
                ulProducts.innerHTML = "<h3>There are no products with your search</h3>";
            }
            this.hasMore = false;
        }

        this.querySelector("#keyword-search").value = q;
        if (order) this.querySelector("#order").value = order;

        // Hide loading indicator
        if (loadingIndicator) {
            loadingIndicator.style.display = 'none';
        }

        this.isLoading = false;
    }

    async render() {
        this.currentOffset = 0;
        this.hasMore = true;
        await this.loadProducts(false);
    }

    async fetchSuggestions(query) {
        if (!query || query.trim().length < 2) {
            return [];
        }

        try {
            // Fetch suggestions from the search API with limit
            const urlParams = new URLSearchParams(location.search);
            const category = urlParams.get("category") ?? "";
            const suggestions = await API.searchProducts(query.trim(), "", category, 10, 0);

            // Extract unique product titles
            const uniqueTitles = [...new Set(suggestions.map(p => p.title))];
            return uniqueTitles.slice(0, 8); // Limit to 8 suggestions
        } catch (error) {
            console.error('Failed to fetch suggestions:', error);
            return [];
        }
    }

    showAutocomplete(suggestions) {
        const dropdown = this.querySelector('#autocomplete-dropdown');
        if (!dropdown) return;

        dropdown.innerHTML = '';

        if (suggestions.length === 0) {
            dropdown.style.display = 'none';
            return;
        }

        suggestions.forEach(suggestion => {
            const li = document.createElement('li');
            li.className = 'autocomplete-item';
            li.textContent = suggestion;

            li.addEventListener('click', () => {
                const input = this.querySelector('#keyword-search');
                if (input) {
                    input.value = suggestion;
                    dropdown.style.display = 'none';

                    // Trigger search
                    const params = new URLSearchParams(window.location.search);
                    params.set('q', suggestion);
                    window.location.search = params.toString();
                }
            });

            dropdown.appendChild(li);
        });

        dropdown.style.display = 'block';
    }

    hideAutocomplete() {
        const dropdown = this.querySelector('#autocomplete-dropdown');
        if (dropdown) {
            // Delay hiding to allow click event to fire
            setTimeout(() => {
                dropdown.style.display = 'none';
            }, 200);
        }
    }

    handleScroll() {
        if (this.isLoading || !this.hasMore) return;

        const scrollPosition = window.innerHeight + window.scrollY;
        const threshold = document.documentElement.scrollHeight - 500; // Load 500px before bottom

        if (scrollPosition >= threshold) {
            this.loadProducts(true);
        }
    }
   
    connectedCallback() {
        this.appendChild(template.content.cloneNode(true));

        this.render();

        // Add keyword search event listener
        const keywordForm = this.querySelector('#keyword-form');
        const keywordInput = this.querySelector('#keyword-search');

        if (keywordForm) {
            keywordForm.addEventListener('submit', (e) => {
                e.preventDefault();
                const input = this.querySelector('#keyword-search');
                if (input && input.value.trim()) {
                    const params = new URLSearchParams(window.location.search);
                    params.set('q', input.value.trim());
                    window.location.search = params.toString();
                }

                const orderSelect = this.querySelector('#order');
                if (orderSelect && orderSelect.value) {
                    const params = new URLSearchParams(window.location.search);
                    params.set('order', orderSelect.value);
                    window.location.search = params.toString();
                }
            });
        }

        // Autocomplete functionality
        if (keywordInput) {
            let debounceTimeout;

            keywordInput.addEventListener('input', async (e) => {
                clearTimeout(debounceTimeout);
                const query = e.target.value;

                if (query.trim().length < 2) {
                    this.hideAutocomplete();
                    return;
                }

                debounceTimeout = setTimeout(async () => {
                    const suggestions = await this.fetchSuggestions(query);
                    this.showAutocomplete(suggestions);
                }, 300); // Debounce 300ms
            });

            keywordInput.addEventListener('blur', () => {
                this.hideAutocomplete();
            });

            keywordInput.addEventListener('focus', async () => {
                if (keywordInput.value.trim().length >= 2) {
                    const suggestions = await this.fetchSuggestions(keywordInput.value);
                    this.showAutocomplete(suggestions);
                }
            });

            // Handle arrow keys for navigation
            keywordInput.addEventListener('keydown', (e) => {
                const dropdown = this.querySelector('#autocomplete-dropdown');
                if (!dropdown || dropdown.style.display === 'none') return;

                const items = dropdown.querySelectorAll('.autocomplete-item');
                const activeItem = dropdown.querySelector('.autocomplete-item.active');
                let currentIndex = Array.from(items).indexOf(activeItem);

                if (e.key === 'ArrowDown') {
                    e.preventDefault();
                    if (activeItem) activeItem.classList.remove('active');
                    currentIndex = (currentIndex + 1) % items.length;
                    items[currentIndex].classList.add('active');
                } else if (e.key === 'ArrowUp') {
                    e.preventDefault();
                    if (activeItem) activeItem.classList.remove('active');
                    currentIndex = currentIndex <= 0 ? items.length - 1 : currentIndex - 1;
                    items[currentIndex].classList.add('active');
                } else if (e.key === 'Enter' && activeItem) {
                    e.preventDefault();
                    activeItem.click();
                } else if (e.key === 'Escape') {
                    this.hideAutocomplete();
                }
            });
        }

        const orderSelect = this.querySelector("#order");
        if (orderSelect) {
            orderSelect.addEventListener("change", () => {
                keywordForm.requestSubmit();
            });
        }

        // Add Product button event listener
        const addProductBtn = this.querySelector('#add-product-btn');
        const productFormModal = this.querySelector('#product-form-modal');
        if (addProductBtn && productFormModal) {
            addProductBtn.addEventListener('click', () => {
                productFormModal.open();
            });
        }

        // Listen for product-created event to refresh the list
        this.addEventListener('product-created', () => {
            this.render();
        });

        // Add scroll event listener for infinite scroll
        this.scrollHandler = this.handleScroll.bind(this);
        window.addEventListener('scroll', this.scrollHandler);
    }

    disconnectedCallback() {
        // Clean up scroll listener when component is removed
        window.removeEventListener('scroll', this.scrollHandler);
    }
}
customElements.define("products-page", ProductsPage);