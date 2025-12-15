let ws = null;
let reconnectInterval = null;

function send(message) {
    if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify(message));
        console.log('Sent:', message);  // DODAJ LOG
    } else {
        console.error('❌ WebSocket not connected');
    }
}

function connect() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/ws`;
    
    console.log('Overlay connecting to:', wsUrl);
    
    ws = new WebSocket(wsUrl);

    ws.onopen = function() {
        console.log('✅ Overlay connected to server');
        
        // Zarejestruj klienta jako overlay
        send({
            type: 'client:register',
            data: { type: 'overlay', id: 'overlay-' + Date.now() }
        });

        if (reconnectInterval) {
            clearInterval(reconnectInterval);
            reconnectInterval = null;
        }
    };

    ws.onmessage = function(event) {
        const msg = JSON.parse(event.data);
        console.log('Overlay received:', msg.type, msg.data);
        
        // Obsługa wiadomości overlay
        handleOverlayMessage(msg);
    };

    ws.onerror = function(error) {
        console.error('❌ Overlay WebSocket error:', error);
    };

    ws.onclose = function() {
        console.log('❌ Overlay disconnected from server');
        
        // Auto-reconnect
        if (!reconnectInterval) {
            reconnectInterval = setInterval(() => {
                console.log('🔄 Overlay attempting to reconnect...');
                connect();
            }, 3000);
        }
    };
}



// Główna funkcja obsługi wiadomości
function handleOverlayMessage(msg) {
    // Obsługa różnych typów wiadomości
    switch(msg.type) {
        case 'overlay:show_transition':
            showTransition();
            break;
            
        case 'overlay:show_text':
            showText(msg.data);
            break;
            
        case 'overlay:hide_all':
            hideAll();
            break;
            
        case 'overlay:update_score':
            updateScore(msg.data);
            break;
            
        default:
            // Ignoruj inne typy wiadomości (CRUD, OBS itp.)
            break;
    }
}

// Funkcja do wyświetlenia przejścia
function showTransition() {
    const transitionBox = document.getElementById('transitionBox');
    if (transitionBox) {
        console.log('uruchomiono showTransition');
        transitionBox.style.display = 'flex';
        
        setTimeout(() => {
            transitionBox.style.display = 'none';
        }, 2000);
    }
}

// Funkcja do wyświetlenia tekstu
function showText(data) {
    const textBox = document.getElementById('textBox');
    if (textBox && data && data.text) {
        textBox.textContent = data.text;
        textBox.style.display = 'block';
        
        if (data.duration) {
            setTimeout(() => {
                textBox.style.display = 'none';
            }, data.duration);
        }
    }
}

// Funkcja do aktualizacji wyniku
function updateScore(data) {
    if (data) {
        const homeScore = document.getElementById('homeScore');
        const awayScore = document.getElementById('awayScore');
        
        if (homeScore && data.home !== undefined) {
            homeScore.textContent = data.home;
        }
        if (awayScore && data.away !== undefined) {
            awayScore.textContent = data.away;
        }
    }
}

// Ukryj wszystkie elementy overlay
function hideAll() {
    const elements = document.querySelectorAll('[id$="Box"]');
    elements.forEach(el => el.style.display = 'none');
}

// Połącz przy starcie
connect();