const { useState } = React;

function AuthPage({ onAuth }) {
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');

    const handleGmailAuth = async () => {
        setLoading(true);
        setError('');

        try {
            const { url } = await apiService.getAuthURL();
            window.location.href = url;
        } catch (err) {
            setError('Failed to get auth URL: ' + err.message);
            setLoading(false);
        }
    };

    return React.createElement('div', null,
        React.createElement('h1', null, 'Gmail Blocker'),
        React.createElement('p', null, 'Cluster your emails and mass unsubscribe from unwanted subscriptions'),

        error && React.createElement('p', { style: { color: 'red' } }, error),

        React.createElement('button', {
            onClick: handleGmailAuth,
            disabled: loading
        }, loading ? 'Loading...' : 'Login with Gmail'),

        React.createElement('p', null, 'Note: You need to set up Gmail OAuth credentials in the backend')
    );
}

window.AuthPage = AuthPage;