const API_BASE = '/api';

// Tab management
function showTab(tabName) {
    // Hide all tabs
    document.querySelectorAll('.tab-content').forEach(tab => {
        tab.classList.remove('active');
    });
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.classList.remove('active');
    });

    // Show selected tab
    document.getElementById(tabName).classList.add('active');
    event.target.classList.add('active');

    // Load data if needed
    if (tabName === 'list') {
        loadItems();
    }
}

// Set today's date as default
document.addEventListener('DOMContentLoaded', function() {
    const today = new Date().toISOString().split('T')[0];
    document.getElementById('date').value = today;
    document.getElementById('analyticsFrom').value = today;
    document.getElementById('analyticsTo').value = today;
    loadItems();
});

// Add new item
async function addItem(event) {
    event.preventDefault();
    const messageEl = document.getElementById('addMessage');
    messageEl.className = 'message';
    messageEl.textContent = '';

    const item = {
        type: document.getElementById('type').value,
        amount: parseFloat(document.getElementById('amount').value),
        date: document.getElementById('date').value,
        category: document.getElementById('category').value,
        notes: document.getElementById('notes').value
    };

    try {
        const response = await fetch(`${API_BASE}/items`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(item)
        });

        const data = await response.json();

        if (response.ok) {
            messageEl.className = 'message success';
            messageEl.textContent = 'Transaction added successfully!';
            document.getElementById('addForm').reset();
            document.getElementById('date').value = new Date().toISOString().split('T')[0];
            setTimeout(() => {
                messageEl.className = 'message';
            }, 3000);
        } else {
            messageEl.className = 'message error';
            messageEl.textContent = data.error || 'Failed to add transaction';
        }
    } catch (error) {
        messageEl.className = 'message error';
        messageEl.textContent = 'Error: ' + error.message;
    }
}

// Load all items
async function loadItems() {
    const messageEl = document.getElementById('listMessage');
    messageEl.className = 'message';
    messageEl.textContent = '';

    const params = new URLSearchParams();
    const type = document.getElementById('filterType').value;
    const category = document.getElementById('filterCategory').value;
    const from = document.getElementById('filterFrom').value;
    const to = document.getElementById('filterTo').value;
    const sortBy = document.getElementById('sortBy').value;
    const sortOrder = document.getElementById('sortOrder').value;

    if (type) params.append('type', type);
    if (category) params.append('category', category);
    if (from) params.append('from', from);
    if (to) params.append('to', to);
    if (sortBy) params.append('sort_by', sortBy);
    if (sortOrder) params.append('sort_order', sortOrder);

    try {
        const response = await fetch(`${API_BASE}/items?${params.toString()}`);
        const items = await response.json();

        if (response.ok) {
            displayItems(items);
        } else {
            messageEl.className = 'message error';
            messageEl.textContent = items.error || 'Failed to load transactions';
        }
    } catch (error) {
        messageEl.className = 'message error';
        messageEl.textContent = 'Error: ' + error.message;
    }
}

// Display items in table
function displayItems(items) {
    const tableEl = document.getElementById('itemsTable');
    
    if (items.length === 0) {
        tableEl.innerHTML = '<p style="text-align: center; padding: 20px; color: #666;">No transactions found.</p>';
        return;
    }

    let html = '<table><thead><tr>';
    html += '<th>ID</th><th>Type</th><th>Amount</th><th>Date</th><th>Category</th><th>Notes</th><th>Actions</th>';
    html += '</tr></thead><tbody>';

    items.forEach(item => {
        const amountClass = item.type === 'income' ? 'amount-income' : 'amount-expense';
        const amountSign = item.type === 'income' ? '+' : '-';
        html += `<tr>
            <td>${item.id}</td>
            <td><span style="text-transform: capitalize;">${item.type}</span></td>
            <td class="${amountClass}">${amountSign} $${item.amount.toFixed(2)}</td>
            <td>${new Date(item.date).toLocaleDateString()}</td>
            <td>${item.category}</td>
            <td>${item.notes || '-'}</td>
            <td>
                <button class="btn btn-edit" onclick="editItem(${item.id})">Edit</button>
                <button class="btn btn-danger" onclick="deleteItem(${item.id})">Delete</button>
            </td>
        </tr>`;
    });

    html += '</tbody></table>';
    tableEl.innerHTML = html;
}

// Edit item
async function editItem(id) {
    try {
        const response = await fetch(`${API_BASE}/items/${id}`);
        const item = await response.json();

        if (response.ok) {
            // Populate form
            document.getElementById('type').value = item.type;
            document.getElementById('amount').value = item.amount;
            document.getElementById('date').value = item.date.split('T')[0];
            document.getElementById('category').value = item.category;
            document.getElementById('notes').value = item.notes || '';

            // Switch to add tab
            showTab('add');
            document.querySelector('.tab-btn').click();

            // Change form to update mode
            const form = document.getElementById('addForm');
            form.onsubmit = async (e) => {
                e.preventDefault();
                await updateItem(id, e);
            };

            const submitBtn = form.querySelector('button[type="submit"]');
            submitBtn.textContent = 'Update Transaction';
            submitBtn.onclick = null;

            // Store original handler
            if (!form.dataset.originalHandler) {
                form.dataset.originalHandler = 'true';
                form.dataset.originalOnsubmit = form.getAttribute('onsubmit');
            }
        }
    } catch (error) {
        alert('Error loading item: ' + error.message);
    }
}

// Update item
async function updateItem(id, event) {
    event.preventDefault();
    const messageEl = document.getElementById('addMessage');
    messageEl.className = 'message';
    messageEl.textContent = '';

    const item = {
        type: document.getElementById('type').value,
        amount: parseFloat(document.getElementById('amount').value),
        date: document.getElementById('date').value,
        category: document.getElementById('category').value,
        notes: document.getElementById('notes').value
    };

    try {
        const response = await fetch(`${API_BASE}/items/${id}`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(item)
        });

        const data = await response.json();

        if (response.ok) {
            messageEl.className = 'message success';
            messageEl.textContent = 'Transaction updated successfully!';
            
            // Reset form
            document.getElementById('addForm').reset();
            document.getElementById('date').value = new Date().toISOString().split('T')[0];
            const submitBtn = document.querySelector('#addForm button[type="submit"]');
            submitBtn.textContent = 'Add Transaction';
            document.getElementById('addForm').onsubmit = addItem;

            // Reload items
            loadItems();
            
            setTimeout(() => {
                messageEl.className = 'message';
            }, 3000);
        } else {
            messageEl.className = 'message error';
            messageEl.textContent = data.error || 'Failed to update transaction';
        }
    } catch (error) {
        messageEl.className = 'message error';
        messageEl.textContent = 'Error: ' + error.message;
    }
}

// Delete item
async function deleteItem(id) {
    if (!confirm('Are you sure you want to delete this transaction?')) {
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/items/${id}`, {
            method: 'DELETE'
        });

        const data = await response.json();

        if (response.ok) {
            loadItems();
            const messageEl = document.getElementById('listMessage');
            messageEl.className = 'message success';
            messageEl.textContent = 'Transaction deleted successfully!';
            setTimeout(() => {
                messageEl.className = 'message';
            }, 3000);
        } else {
            alert('Error: ' + (data.error || 'Failed to delete transaction'));
        }
    } catch (error) {
        alert('Error: ' + error.message);
    }
}

// Load analytics
async function loadAnalytics() {
    const messageEl = document.getElementById('analyticsMessage');
    messageEl.className = 'message';
    messageEl.textContent = '';

    const from = document.getElementById('analyticsFrom').value;
    const to = document.getElementById('analyticsTo').value;
    const type = document.getElementById('analyticsType').value;
    const category = document.getElementById('analyticsCategory').value;

    if (!from || !to) {
        messageEl.className = 'message error';
        messageEl.textContent = 'Please select both from and to dates';
        return;
    }

    const params = new URLSearchParams();
    params.append('from', from);
    params.append('to', to);
    if (type) params.append('type', type);
    if (category) params.append('category', category);

    try {
        const response = await fetch(`${API_BASE}/analytics?${params.toString()}`);
        const analytics = await response.json();

        if (response.ok) {
            displayAnalytics(analytics);
        } else {
            messageEl.className = 'message error';
            messageEl.textContent = analytics.error || 'Failed to load analytics';
        }
    } catch (error) {
        messageEl.className = 'message error';
        messageEl.textContent = 'Error: ' + error.message;
    }
}

// Display analytics
function displayAnalytics(analytics) {
    const resultsEl = document.getElementById('analyticsResults');
    
    const html = `
        <div class="analytics-grid">
            <div class="analytics-card">
                <h3>Total Sum</h3>
                <div class="value">$${analytics.sum.toFixed(2)}</div>
                <div class="label">Sum of all amounts</div>
            </div>
            <div class="analytics-card">
                <h3>Average</h3>
                <div class="value">$${analytics.avg.toFixed(2)}</div>
                <div class="label">Average transaction amount</div>
            </div>
            <div class="analytics-card">
                <h3>Count</h3>
                <div class="value">${analytics.count}</div>
                <div class="label">Total transactions</div>
            </div>
            <div class="analytics-card">
                <h3>Median</h3>
                <div class="value">$${analytics.median.toFixed(2)}</div>
                <div class="label">Median transaction amount</div>
            </div>
            <div class="analytics-card">
                <h3>90th Percentile</h3>
                <div class="value">$${analytics.percentile90.toFixed(2)}</div>
                <div class="label">90% of transactions below this</div>
            </div>
        </div>
    `;

    resultsEl.innerHTML = html;
}

// Export CSV
function exportCSV() {
    const params = new URLSearchParams();
    const type = document.getElementById('filterType').value;
    const category = document.getElementById('filterCategory').value;
    const from = document.getElementById('filterFrom').value;
    const to = document.getElementById('filterTo').value;

    if (type) params.append('type', type);
    if (category) params.append('category', category);
    if (from) params.append('from', from);
    if (to) params.append('to', to);

    window.location.href = `${API_BASE}/items/export/csv?${params.toString()}`;
}

