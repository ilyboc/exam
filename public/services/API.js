export const API = {
    baseURL: "/api/",
    getCategories: async () => {
        return await API.fetch("categories/");
    },
    getProductById: async (id) => {
        return await API.fetch(`products/${id}`);
    },
    searchProducts: async (q, order, category, limit, offset) => {
        const params = {q, order, category};
        if (limit !== undefined) params.limit = limit;
        if (offset !== undefined) params.offset = offset;
        return await API.fetch(`products/search/`, params);
    },
    getAnalytics: async () => {
        return await API.fetch("analytics/");
    },

    register: async (name, email, password) => {
        return await API.send("account/register/", {name, email, password})
    },
    login: async (email, password) => {
        return await API.send("account/authenticate/", {email, password})
    },
    getFavorites: async () => {
        return await API.fetch("account/favorites")
    },
    getWatchlist: async () => {
        return await API.fetch("account/watchlist")
    },
    saveToCollection: async (product_id, collection) => {
        return await API.send("account/save-to-collection/", {
            product_id, collection
        })
    },
    send: async (serviceName, data) => {
        try {
            const response = await fetch(API.baseURL + serviceName, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "Authorization": app.Store.jwt ? `Bearer ${app.Store.jwt}` : null
                },
                body: JSON.stringify(data)
            });
            const result = await response.json();
            return result;    
        } catch (e) {
            console.error(e);
        }
    },
    fetch: async (serviceName, args) => {
        try {
            const queryString = args ? new URLSearchParams(args).toString() : "";
            const response = await fetch(API.baseURL + serviceName + "?" + queryString,
                {
                    headers: {
                        "Authorization": app.Store.jwt ? `Bearer ${app.Store.jwt}` : null
                    }
                }
            );
            const result = await response.json();
            return result;    
        } catch (e) {
            console.error(e);
        }
    }
}