const template = document.createElement("template");
template.innerHTML = `
     <section>
            <h2>Log in</h2>
            <form onsubmit="app.login(event)">
                <label for="login-email">E-mail</label>
                <input id="login-email" required type="email" 
                       autocomplete="email webauthn">
                
                <label for="login-password">Password</label>
                <input id="login-password" type="password" autocomplete="current-password">
                
                <button>Log In</button>
                <button type="button" onclick="app.loginWithPasskey()">Login with Passkey</button>


                <p>If you don't have an account, please 
                    <a href="/account/register">register</a>.</p>
            </form>
        </section>
`;

export class LoginPage extends HTMLElement {

    connectedCallback() {
        const content = template.content.cloneNode(true);
        this.appendChild(content);  
    }
}

customElements.define("login-page", LoginPage)