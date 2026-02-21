export const UI = {
    showToast: (message, isError = false) => {
        const toast = document.getElementById('toast');
        toast.textContent = message;
        toast.style.backgroundColor = isError ? 'var(--danger-color)' : 'var(--card-bg)';
        toast.style.display = 'block';
        setTimeout(() => {
            toast.style.display = 'none';
        }, 3000);
    },

    toggleSidebar: () => {
        const sidebar = document.getElementById('sidebar');
        sidebar.classList.toggle('collapsed');
    },

    setConnected: (connected) => {
        if (connected) {
            document.getElementById('login-screen').classList.add('hidden');
            document.getElementById('dashboard').classList.remove('hidden');
        } else {
            document.getElementById('dashboard').classList.add('hidden');
            document.getElementById('login-screen').classList.remove('hidden');
            document.getElementById('key-list-container').innerHTML = '';
        }
    },

    renderKeyList: (items, append = false) => {
        const container = document.getElementById('key-list-container');
        if (!append) container.innerHTML = '';

        if (!items) return;

        items.forEach(item => {
            const el = document.createElement('div');
            el.className = 'key-item';

            // We need to bind click events later or pass handlers
            // For now, let's just create the HTML string with data attributes
            // and handle clicks with event delegation in events.js?
            // OR we can expose a global handler via window (uglier)
            // Better: Dispatch custom events or use a callback if we refactor logic.
            // Let's stick to inline onclick for simplicity in migration, 
            // BUT since we are modules, 'app.editKey' won't be global unless we expose it.
            // STRATEGY: Attach event listeners directly here.

            el.innerHTML = `
                <div class="key-name">${item.key}</div>
                <div class="key-actions">
                    <button class="btn btn-secondary edit-btn" data-key="${item.key}">Edit</button>
                    <button class="btn btn-danger delete-btn" data-key="${item.key}">Delete</button>
                </div>
            `;

            // Add click listener for row (view)
            el.addEventListener('click', (e) => {
                // If clicked button, ignore
                if (e.target.tagName === 'BUTTON') return;
                // Dispatch view event
                document.dispatchEvent(new CustomEvent('view-key', { detail: item.key }));
            });

            // Add button listeners
            el.querySelector('.edit-btn').addEventListener('click', (e) => {
                e.stopPropagation(); // Stop row click
                document.dispatchEvent(new CustomEvent('edit-key', { detail: item.key }));
            });

            el.querySelector('.delete-btn').addEventListener('click', (e) => {
                e.stopPropagation();
                document.dispatchEvent(new CustomEvent('delete-key', { detail: item.key }));
            });

            container.appendChild(el);
        });
    },

    // Modals
    showConfirmModal: (message, yesLabel, onYes) => {
        document.getElementById('confirm-message').textContent = message;
        document.getElementById('confirm-btn-yes').textContent = yesLabel;
        document.getElementById('confirm-modal').classList.remove('hidden');

        const btn = document.getElementById('confirm-btn-yes');
        const newBtn = btn.cloneNode(true);
        btn.parentNode.replaceChild(newBtn, btn);

        newBtn.onclick = onYes;
    },

    closeConfirmModal: () => {
        document.getElementById('confirm-modal').classList.add('hidden');
    },

    showCreateModal: () => {
        document.getElementById('modal-title').textContent = "Create Key";
        document.getElementById('edit-key-name').value = "";
        document.getElementById('edit-key-name').readOnly = false;
        document.getElementById('edit-key-value').value = "";
        document.getElementById('edit-key-ttl').value = "0";
        document.getElementById('editor-modal').classList.remove('hidden');
    },

    showEditModal: (item) => {
        document.getElementById('modal-title').textContent = "Edit Key";
        document.getElementById('edit-key-name').value = item.key;
        document.getElementById('edit-key-name').readOnly = true;

        let val = item.value;
        if (typeof val === 'object') {
            val = JSON.stringify(val, null, 2);
        }
        document.getElementById('edit-key-value').value = val;
        document.getElementById('edit-key-ttl').value = item.expiration;

        document.getElementById('editor-modal').classList.remove('hidden');
    },

    closeEditorModal: () => {
        document.getElementById('editor-modal').classList.add('hidden');
    },

    showViewModal: (item) => {
        document.getElementById('view-key-name').value = item.key;
        let val = item.value;
        if (typeof val === 'object') {
            val = JSON.stringify(val, null, 2);
        }
        document.getElementById('view-key-value').value = val;
        document.getElementById('view-key-meta').textContent = `Flags: ${item.flags} | Expiration: ${item.expiration}`;
        document.getElementById('view-modal').classList.remove('hidden');
    },

    closeViewModal: () => {
        document.getElementById('view-modal').classList.add('hidden');
    }
};
