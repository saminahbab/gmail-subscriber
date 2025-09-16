const { useState, useEffect } = React;

function Dashboard({ user }) {
    const [clusters, setClusters] = useState([]);
    const [selectedClusters, setSelectedClusters] = useState(new Set());
    const [loading, setLoading] = useState(false);
    const [message, setMessage] = useState('');
    const [days, setDays] = useState(7);

    const fetchEmails = async () => {
        setLoading(true);
        setMessage('');

        try {
            const data = await apiService.fetchEmails(user.email, days);
            setClusters(data.clusters || []);
            setMessage(`Found ${data.count} emails clustered into ${data.clusters?.length || 0} subscriptions`);
        } catch (err) {
            setMessage('Error: ' + err.message);
        }

        setLoading(false);
    };

    const handleClusterSelect = (clusterId, isSelected) => {
        const newSelected = new Set(selectedClusters);
        if (isSelected) {
            newSelected.add(clusterId);
        } else {
            newSelected.delete(clusterId);
        }
        setSelectedClusters(newSelected);
    };

    const handleBulkUnsubscribe = async () => {
        if (selectedClusters.size === 0) {
            setMessage('No clusters selected');
            return;
        }

        if (!confirm(`Are you sure you want to unsubscribe from ${selectedClusters.size} subscription(s)?`)) {
            return;
        }

        setLoading(true);

        try {
            const result = await apiService.bulkUnsubscribe(Array.from(selectedClusters));
            setMessage(`Success: ${result.success?.length || 0}, Failed: ${result.failed?.length || 0}`);
            setSelectedClusters(new Set());
        } catch (err) {
            setMessage('Error: ' + err.message);
        }

        setLoading(false);
    };

    return React.createElement('div', null,
        React.createElement('h1', null, 'Gmail Blocker Dashboard'),
        React.createElement('p', null, `Logged in as: ${user.email}`),

        React.createElement('div', null,
            React.createElement('label', null, 'Days to scan: '),
            React.createElement('input', {
                type: 'number',
                value: days,
                onChange: (e) => setDays(parseInt(e.target.value) || 7),
                min: 1,
                max: 30
            }),
            ' ',
            React.createElement('button', {
                onClick: fetchEmails,
                disabled: loading
            }, loading ? 'Loading...' : 'Fetch Emails')
        ),

        message && React.createElement('p', null, message),

        clusters.length > 0 && React.createElement('div', null,
            React.createElement('h2', null, 'Email Subscriptions'),
            React.createElement('p', null, `Select subscriptions to unsubscribe from (${selectedClusters.size} selected)`),

            React.createElement('button', {
                onClick: handleBulkUnsubscribe,
                disabled: loading || selectedClusters.size === 0
            }, `Unsubscribe from ${selectedClusters.size} selected`),

            clusters.map(cluster =>
                React.createElement(ClusterCard, {
                    key: cluster.id,
                    cluster: cluster,
                    isSelected: selectedClusters.has(cluster.id),
                    onSelect: handleClusterSelect
                })
            )
        )
    );
}

window.Dashboard = Dashboard;