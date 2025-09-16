const { useState, useEffect } = React;

function App() {
    const [user, setUser] = useState(null);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        // Check for OAuth callback
        const urlParams = new URLSearchParams(window.location.search);
        const code = urlParams.get('code');

        if (code) {
            handleOAuthCallback(code);
        } else {
            setLoading(false);
        }
    }, []);

    const handleOAuthCallback = async (code) => {
        try {
            const userData = await apiService.handleCallback(code);
            setUser(userData);
            // Clear URL parameters
            window.history.replaceState({}, document.title, window.location.pathname);
        } catch (err) {
            console.error('OAuth callback failed:', err);
        }
        setLoading(false);
    };

    if (loading) {
        return React.createElement('div', null, 'Loading...');
    }

    return React.createElement('div', null,
        user
            ? React.createElement(Dashboard, { user })
            : React.createElement(AuthPage, { onAuth: setUser })
    );
}

ReactDOM.render(React.createElement(App), document.getElementById('root'));