import { AccountPage } from "../components/AccountPage.js"
import { HomePage } from "../components/DashboardPage.js"
import { LoginPage } from "../components/LoginPage.js"
import { ProductDetailsPage } from "../components/ProductDetailsPage.js"
import { ProductsPage } from "../components/ProductsPage.js"
import { RegisterPage } from "../components/RegisterPage.js"

export const routes = [
    {
        path: "/",
        component: HomePage
    },
    {
        path: /\/products\/(\d+)/,
        component: ProductDetailsPage   // products/14
    },
    {
        path: "/products",  // search results
        component: ProductsPage
    },
    {
        path: "/account/register",
        component: RegisterPage
    },
    {
        path: "/account/login",
        component: LoginPage
    },
    {
        path: "/account/",
        component: AccountPage,
        loggedIn: true
    },
]