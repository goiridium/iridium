export function registerDarkMode(Alpine) {
    Alpine.store('darkMode', {
        on: false,

        init() {
            this.on = localStorage.getItem('theme') === 'dark';
            this.apply();
        },

        toggle() {
            this.on = !this.on;
            localStorage.setItem('theme', this.on ? 'dark' : 'light');
            this.apply();
        },

        apply() {
            document.documentElement.className = this.on ? 'dark' : 'light';
        }
    });

    Alpine.data('theme_switcher', () => ({
        toggle() {
            Alpine.store('darkMode').toggle();
        }
    }));
}