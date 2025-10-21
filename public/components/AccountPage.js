const template = document.createElement("template");
template.innerHTML = `
    <section id="account">
        <h2>You are Logged In</h2>

        <button onclick="app.logout()">Log out</button>
        <button onclick="app.Router.go('/account/favorites')">Your Favorites</button>
        <button onclick="app.Router.go('/account/watchlist')">Your Watchlist</button>
        <button onclick="app.addNewPasskey()">Add a New Passkey for faster login</button>
    </section>
`;

export class AccountPage extends HTMLElement {

    connectedCallback() {
        const content = template.content.cloneNode(true);
        this.appendChild(content);  
    }
}

customElements.define("account-page", AccountPage)