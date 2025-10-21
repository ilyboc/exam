export class ProductItemComponent extends HTMLElement {
    constructor(product) {
        super();
        this.product = product;
    }

    connectedCallback() {
        const url = "/products/" + this.product.id;
        this.innerHTML = `
            <a class="navlink" href="#" 
                onclick="event.preventDefault();app.Router.go('${url}')">
                <article>
                    <img src="${this.product.thumbnail}" 
                        alt="${this.product.title} Poster">
                    <p>${this.product.title} (${this.product.price})</p>
                    <!-- <p>${this.product.description}</p> -->
                </article>
            </a>
        `;
    }
}

customElements.define("product-item", ProductItemComponent)