import { API } from "../services/API.js";

export class SideMenu extends HTMLElement {

    constructor() {
        super();
        this.categories = [];
        this.isCollapsed = window.innerWidth < 768;
        this.currentPath = window.location.pathname;
        this.currentCategory = this.getCurrentCategory();
    }

    getCurrentCategory() {
        const urlParams = new URLSearchParams(window.location.search);
        return urlParams.get('category');
    }

    isActive(path, categoryId = null) {
        // Check if we're on the home/dashboard page
        if (path === '/' && this.currentPath === '/') {
            return true;
        }

        // Check if we're on products page
        if (path.includes('/products')) {
            if (this.currentPath !== '/products' && !this.currentPath.includes('/products')) {
                return false;
            }

            // If no category specified, check if current page also has no category
            if (!categoryId && !this.currentCategory) {
                return true;
            }

            // Check if category matches
            return categoryId && this.currentCategory === String(categoryId);
        }

        return false;
    }

    async loadCategories() {
        try {
            this.categories = await API.getCategories();
            this.render();
        } catch (error) {
            console.error("Failed to load categories:", error);
        }
    }

    toggleMenu() {
        this.isCollapsed = !this.isCollapsed;
        this.render();
    }

    handleResize() {
        const shouldCollapse = window.innerWidth < 768;
        if (shouldCollapse !== this.isCollapsed) {
            this.isCollapsed = shouldCollapse;
            this.render();
        }
    }

    handleNavigation() {
        this.currentPath = window.location.pathname;
        this.currentCategory = this.getCurrentCategory();
        this.render();
    }

    render() {
        const menuClass = this.isCollapsed ? 'collapsed' : 'expanded';

        this.innerHTML = `
            <aside class="side-menu ${menuClass}">
                <button class="menu-toggle" onclick="this.closest('side-menu').toggleMenu()">
                    ${this.isCollapsed ? '☰' : '✕'}
                </button>

                <nav class="menu-content">
                    <ul class="category-list">
                        <li>
                            <a href="/products" class="category-item ${this.isActive('/products') ? 'active' : ''}">
                                <span class="category-icon">📦</span>
                                All Products
                            </a>
                        </li>
                        ${this.categories.map(category => `
                            <li>
                                <a href="/products?category=${category.id}"
                                   class="category-item ${this.isActive('/products', category.id) ? 'active' : ''}">
                                    <span class="category-icon">🏷️</span>
                                    ${category.name}
                                </a>
                            </li>
                        `).join('')}
                    </ul>
                </nav>
            </aside>
        `;
    }

    connectedCallback() {
        this.render();
        this.loadCategories();

        // Handle window resize
        this.resizeHandler = this.handleResize.bind(this);
        window.addEventListener('resize', this.resizeHandler);

        // Handle navigation changes (for SPA routing)
        this.navigationHandler = this.handleNavigation.bind(this);
        window.addEventListener('popstate', this.navigationHandler);
    }

    disconnectedCallback() {
        window.removeEventListener('resize', this.resizeHandler);
        window.removeEventListener('popstate', this.navigationHandler);
    }
}

customElements.define("side-menu", SideMenu);
