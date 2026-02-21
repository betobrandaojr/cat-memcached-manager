export const API = {
    connect: async (url) => {
        const res = await fetch('/api/connect', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ address: url })
        });
        if (!res.ok) {
            const data = await res.text();
            throw new Error(data);
        }
        return true;
    },

    disconnect: async () => {
        await fetch('/api/disconnect', { method: 'POST' });
    },

    getKeys: async (limit, offset, search) => {
        const params = new URLSearchParams({
            limit: limit,
            offset: offset,
            search: search
        });
        const res = await fetch(`/api/keys?${params}`);
        if (!res.ok) throw new Error("Failed to fetch keys");
        return await res.json();
    },

    getKey: async (key) => {
        const res = await fetch(`/api/key/${key}`);
        if (!res.ok) throw new Error("Failed to fetch key details");
        return await res.json();
    },

    saveKey: async (key, value, expiration) => {
        const res = await fetch('/api/key', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ key, value, expiration })
        });
        if (!res.ok) throw new Error("Failed to save key");
        return true;
    },

    deleteKey: async (key) => {
        const res = await fetch(`/api/key/${key}`, { method: 'DELETE' });
        if (!res.ok) throw new Error("Failed to delete key");
        return true;
    }
};
