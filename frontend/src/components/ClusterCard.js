function ClusterCard({ cluster, isSelected, onSelect }) {
    return React.createElement('div', {
        style: {
            border: '1px solid #ccc',
            padding: '10px',
            margin: '10px 0',
            backgroundColor: isSelected ? '#f0f0f0' : 'white'
        }
    },
        React.createElement('label', null,
            React.createElement('input', {
                type: 'checkbox',
                checked: isSelected,
                onChange: (e) => onSelect(cluster.id, e.target.checked),
                disabled: !cluster.canUnsubscribe
            }),
            ' ',
            cluster.name
        ),

        React.createElement('p', null, `Domain: ${cluster.domain}`),
        React.createElement('p', null, `Emails: ${cluster.count}`),
        React.createElement('p', null, `Can unsubscribe: ${cluster.canUnsubscribe ? 'Yes' : 'No'}`),

        cluster.emails.length > 0 && React.createElement('details', null,
            React.createElement('summary', null, 'Show emails'),
            React.createElement('ul', null,
                cluster.emails.slice(0, 5).map((email, index) =>
                    React.createElement('li', { key: index },
                        `${email.subject} (${email.from})`
                    )
                ),
                cluster.emails.length > 5 && React.createElement('li', null, `... and ${cluster.emails.length - 5} more`)
            )
        )
    );
}

window.ClusterCard = ClusterCard;