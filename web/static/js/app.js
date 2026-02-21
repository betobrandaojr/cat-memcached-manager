import { API } from './modules/api.js';
import { UI } from './modules/ui.js';
import { setupEventListeners } from './modules/events.js';

class App {
    constructor() {
        this.state = {
            connected: false,
            keys: [],
            offset: 0,
            limit: 20,
            searchQuery: "",
            isLoading: false,
            total: 0,
            searchTimeout: null
        };
    }

    init() {
        setupEventListeners(this);
    }

    // --- Actions ---

    handleNav(action) {
        // Expand sidebar if collapsed
        const sidebar = document.getElementById('sidebar');
        if (sidebar && sidebar.classList.contains('collapsed')) {
            sidebar.classList.remove('collapsed');
        }

        if (action === 'keys') this.showKeys();
        if (action === 'create') UI.showCreateModal();
        if (action === 'disconnect') this.confirmDisconnect();
    }

    async connect() {
        const url = document.getElementById('server-url').value;
        const errorMsg = document.getElementById('login-error');

        if (!url || url.trim() === "") {
            errorMsg.textContent = "Please enter a valid server address";
            errorMsg.classList.add('visible');
            setTimeout(() => errorMsg.classList.remove('visible'), 3000);
            return;
        }

        try {
            await API.connect(url);
            this.state.connected = true;
            UI.setConnected(true);
            this.clearSearchState();
            this.loadKeys(true);
        } catch (err) {
            errorMsg.textContent = err.message;
            errorMsg.classList.add('visible');
            setTimeout(() => errorMsg.classList.remove('visible'), 10000);
        }
    }

    confirmDisconnect() {
        UI.showConfirmModal("Are you sure you want to disconnect?", "Disconnect", () => this.disconnect());
    }

    async disconnect() {
        try {
            await API.disconnect();
        } catch (e) {
            console.error(e);
        }
        this.state.connected = false;
        UI.setConnected(false);
        this.state.keys = [];
        this.state.offset = 0;
        UI.closeConfirmModal();
    }

    // --- Keys ---

    showKeys() {
        document.getElementById('page-title').textContent = 'Keys';
        this.clearSearch();
    }

    clearSearchState() {
        this.state.searchQuery = "";
        const input = document.getElementById('search-input');
        if (input) input.value = "";
        const btn = document.getElementById('clear-search-btn');
        if (btn) btn.classList.add('hidden');
    }

    clearSearch() {
        this.clearSearchState();
        this.loadKeys(true);
    }

    handleSearchInput(e) {
        const val = e.target.value;
        this.state.searchQuery = val;

        const btn = document.getElementById('clear-search-btn');
        if (val.length > 0) btn.classList.remove('hidden');
        else btn.classList.add('hidden');

        clearTimeout(this.state.searchTimeout);
        this.state.searchTimeout = setTimeout(() => {
            this.loadKeys(true);
        }, 300);
    }

    async loadKeys(reset = false) {
        if (reset) {
            this.state.offset = 0;
            this.state.keys = [];
            document.getElementById('key-list-container').innerHTML = '';
        }

        if (this.state.isLoading) return;
        this.state.isLoading = true;

        try {
            const data = await API.getKeys(this.state.limit, this.state.offset, this.state.searchQuery);
            this.state.total = data.total;

            if (data.items) {
                UI.renderKeyList(data.items, true);
                this.state.offset += data.items.length;
            }
        } catch (err) {
            UI.showToast(err.message, true);
        } finally {
            this.state.isLoading = false;
        }
    }

    loadMore() {
        this.loadKeys();
    }

    async saveKey() {
        const key = document.getElementById('edit-key-name').value;
        const valStr = document.getElementById('edit-key-value').value;
        const ttl = parseInt(document.getElementById('edit-key-ttl').value);
        const isEdit = document.getElementById('edit-key-name').readOnly;

        if (!key) {
            UI.showToast("Key name is required", true);
            return;
        }

        const doSave = async () => {
            let value;
            try {
                value = JSON.parse(valStr);
            } catch (e) {
                value = valStr;
            }

            try {
                await API.saveKey(key, value, ttl);
                UI.showToast("Key saved successfully");
                UI.closeEditorModal();
                UI.closeConfirmModal();
                setTimeout(() => this.loadKeys(true), 1000);
            } catch (err) {
                UI.showToast(err.message, true);
            }
        };

        if (isEdit) {
            UI.showConfirmModal(`Are you sure you want to update key "${key}"?`, "Update", doSave);
        } else {
            doSave();
        }
    }

    async viewKey(key) {
        try {
            const item = await API.getKey(key);
            UI.showViewModal(item);
        } catch (err) {
            UI.showToast(err.message, true);
        }
    }

    async editKey(key) {
        try {
            const item = await API.getKey(key);
            UI.showEditModal(item);
        } catch (err) {
            UI.showToast(err.message, true);
        }
    }

    deleteKey(key) {
        UI.showConfirmModal(`Are you sure you want to delete key "${key}"?`, "Delete", async () => {
            try {
                await API.deleteKey(key);
                UI.showToast("Key deleted");
                UI.closeConfirmModal();
                setTimeout(() => this.loadKeys(true), 1000);
            } catch (err) {
                UI.showToast(err.message, true);
            }
        });
    }
}

// Initialize
const app = new App();
// Export app instance if needed for debugging or make it global for quick hacks (optional)
window.app = app;

document.addEventListener('DOMContentLoaded', () => {
    app.init();
});
