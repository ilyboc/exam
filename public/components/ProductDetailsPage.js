import { API } from "../services/API.js";

const template = document.createElement('template');
template.innerHTML = `
    <div class="page-layout">
        <side-menu></side-menu>
        <article id="product-details" class="main-content">
            <div class="product-loading">
                <animated-loading elements="3"></animated-loading>
            </div>
        </article>
    </div>
`;

export class ProductDetailsPage extends HTMLElement {

    constructor() {
        super();
        this.productId = null;
        this.product = null;
    }

    createProductHTML(product) {
        const originalPrice = product.price || 0;
        const discount = product.discount_percentage || 0;
        const discountedPrice = originalPrice - (originalPrice * discount / 100);

        const primaryImage = product.images && product.images.length > 0
            ? product.images[0].image_url
            : product.thumbnail || '/images/placeholder.png';

        return `
            <div class="product-header">
                <button class="back-button" onclick="history.back()">← Back</button>
                <h1>${product.title}</h1>
                ${product.brand ? `<p class="brand">by ${product.brand}</p>` : ''}
            </div>

            <div class="product-content">
                <div class="product-gallery">
                    <div class="main-image">
                        <img id="main-product-image" src="${primaryImage}" alt="${product.title}">
                    </div>
                    ${product.images && product.images.length > 1 ? `
                        <div class="image-thumbnails">
                            ${product.images.map((img, index) => `
                                <img src="${img.image_url}"
                                     alt="Thumb ${index + 1}"
                                     class="thumbnail ${index === 0 ? 'active' : ''}"
                                     data-image="${img.image_url}">
                            `).join('')}
                        </div>
                    ` : ''}
                </div>

                <div class="product-info">
                    <div class="price-section">
                        ${discount > 0 ? `
                            <div class="pricing">
                                <span class="discounted-price">$${discountedPrice.toFixed(2)}</span>
                                <span class="original-price">$${originalPrice.toFixed(2)}</span>
                                <span class="discount-badge">-${discount}%</span>
                            </div>
                        ` : `
                            <div class="pricing">
                                <span class="current-price">$${originalPrice.toFixed(2)}</span>
                            </div>
                        `}
                    </div>

                    ${product.rating ? `
                        <div class="rating">
                            <span class="stars">${this.renderStars(product.rating)}</span>
                            <span class="rating-value">${product.rating.toFixed(2)} / 5.0</span>
                        </div>
                    ` : ''}

                    <div class="product-meta">
                        ${product.category ? `
                            <div class="meta-item">
                                <span class="meta-label">Category:</span>
                                <span class="meta-value">${product.category.name}</span>
                            </div>
                        ` : ''}

                        ${product.sku ? `
                            <div class="meta-item">
                                <span class="meta-label">SKU:</span>
                                <span class="meta-value">${product.sku}</span>
                            </div>
                        ` : ''}

                        ${product.availability_status ? `
                            <div class="meta-item">
                                <span class="meta-label">Availability:</span>
                                <span class="meta-value">${product.availability_status}</span>
                            </div>
                        ` : ''}

                        ${product.stock !== null ? `
                            <div class="meta-item">
                                <span class="meta-label">In Stock:</span>
                                <span class="meta-value">${product.stock} units</span>
                            </div>
                        ` : ''}
                    </div>

                    ${product.description ? `
                        <div class="description">
                            <h3>Description</h3>
                            <p>${product.description}</p>
                        </div>
                    ` : ''}
                </div>
            </div>

            ${product.warranty_information || product.shipping_information || product.return_policy ? `
                <div class="product-details-section">
                    <h3>Additional Information</h3>
                    <div class="details-grid">
                        ${product.warranty_information ? `
                            <div class="detail-card">
                                <h4>🛡️ Warranty</h4>
                                <p>${product.warranty_information}</p>
                            </div>
                        ` : ''}

                        ${product.shipping_information ? `
                            <div class="detail-card">
                                <h4>🚚 Shipping</h4>
                                <p>${product.shipping_information}</p>
                            </div>
                        ` : ''}

                        ${product.return_policy ? `
                            <div class="detail-card">
                                <h4>↩️ Returns</h4>
                                <p>${product.return_policy}</p>
                            </div>
                        ` : ''}
                    </div>
                </div>
            ` : ''}

            ${product.weight || product.width || product.height || product.depth ? `
                <div class="product-details-section">
                    <h3>Specifications</h3>
                    <div class="specs-table">
                        ${product.weight ? `
                            <div class="spec-row">
                                <span class="spec-label">Weight:</span>
                                <span class="spec-value">${product.weight} kg</span>
                            </div>
                        ` : ''}
                        ${product.width || product.height || product.depth ? `
                            <div class="spec-row">
                                <span class="spec-label">Dimensions:</span>
                                <span class="spec-value">
                                    ${product.width || 0} × ${product.height || 0} × ${product.depth || 0} cm
                                </span>
                            </div>
                        ` : ''}
                    </div>
                </div>
            ` : ''}
        `;
    }

    renderStars(rating) {
        const fullStars = Math.floor(rating);
        const hasHalfStar = rating % 1 >= 0.5;
        const emptyStars = 5 - fullStars - (hasHalfStar ? 1 : 0);
        return '★'.repeat(fullStars) +
               (hasHalfStar ? '★' : '') +
               '☆'.repeat(emptyStars);
    }

    setupEventListeners() {
        // Thumbnail clicks
        this.querySelectorAll('.thumbnail').forEach(thumb => {
            thumb.addEventListener('click', () => {
                const imageUrl = thumb.dataset.image;
                const mainImage = this.querySelector('#main-product-image');
                if (mainImage && imageUrl) {
                    mainImage.src = imageUrl;
                }
                this.querySelectorAll('.thumbnail').forEach(t => t.classList.remove('active'));
                thumb.classList.add('active');
            });
        });

        // Quantity controls
        const incrementBtn = this.querySelector('#increment');
        const decrementBtn = this.querySelector('#decrement');
        const quantityInput = this.querySelector('#quantity');

        if (incrementBtn && quantityInput) {
            incrementBtn.addEventListener('click', () => {
                const max = parseInt(quantityInput.max);
                const current = parseInt(quantityInput.value);
                if (current < max) {
                    quantityInput.value = current + 1;
                }
            });
        }

        if (decrementBtn && quantityInput) {
            decrementBtn.addEventListener('click', () => {
                const min = parseInt(quantityInput.min);
                const current = parseInt(quantityInput.value);
                if (current > min) {
                    quantityInput.value = current - 1;
                }
            });
        }
    }

    async loadProduct(id) {
        this.productId = id;

        try {
            this.product = await API.getProductById(id);

            const container = this.querySelector('#product-details');
            if (container) {
                container.innerHTML = this.createProductHTML(this.product);
                this.setupEventListeners();
            }
        } catch (error) {
            console.error('Failed to load product:', error);
            const container = this.querySelector('#product-details');
            if (container) {
                container.innerHTML = `
                    <div class="error-message">
                        <h2>Product Not Found</h2>
                        <p>Sorry, we could not find the product you are looking for.</p>
                        <button onclick="history.back()">Go Back</button>
                    </div>
                `;
            }
        }
    }

    connectedCallback() {
        this.appendChild(template.content.cloneNode(true));

        const match = window.location.pathname.match(/\/products\/(\d+)/);
        if (match && match[1]) {
            this.loadProduct(parseInt(match[1]));
        }
    }
}

customElements.define("product-details-page", ProductDetailsPage);
