import { UI } from './ui.js';

export function setupEventListeners(app) {
    // Login
    document.querySelector('.login-box button')?.addEventListener('click', () => app.connect());

    // Navigation
    document.getElementById('sidebar-toggle')?.addEventListener('click', () => UI.toggleSidebar());
    document.getElementById('mobile-menu-btn')?.addEventListener('click', () => UI.toggleSidebar());

    // Sidebar Items
    document.querySelectorAll('.nav-item').forEach(el => {
        el.addEventListener('click', (e) => {
            const action = el.getAttribute('data-action');
            if (action) app.handleNav(action);
        });
    });

    // Search
    document.getElementById('search-input')?.addEventListener('input', (e) => app.handleSearchInput(e));
    document.getElementById('clear-search-btn')?.addEventListener('click', () => app.clearSearch());

    // Load More
    document.querySelector('#keys-view button')?.addEventListener('click', () => app.loadMore());

    // Modal Actions
    // Create/Edit
    document.querySelector('#editor-modal .btn-secondary')?.addEventListener('click', () => UI.closeEditorModal());
    document.querySelector('#editor-modal .btn-primary')?.addEventListener('click', () => app.saveKey());

    // View
    document.querySelector('#view-modal .btn-secondary')?.addEventListener('click', () => UI.closeViewModal());

    // Custom Events from UI rendering
    document.addEventListener('view-key', (e) => app.viewKey(e.detail));
    document.addEventListener('edit-key', (e) => app.editKey(e.detail));
    document.addEventListener('delete-key', (e) => app.deleteKey(e.detail));
}
