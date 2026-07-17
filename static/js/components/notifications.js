export default () => ({
    toasts: [],
    toastsHovered: false,
    expanded: false,
    layout: 'default',
    position: 'top-center',
    paddingBetweenToasts: 15,

    init() {
        if(this.layout === 'expanded'){
            this.expanded = true;
        }

        this.stackToasts();

        this.$watch('toastsHovered', (value) => {
            if(this.layout === 'default'){
                if(this.position.includes('bottom')){
                    this.resetBottom();
                } else {
                    this.resetTop();
                }

                if(value){
                    this.expanded = true;
                    this.stackToasts();
                } else {
                    this.expanded = false;
                    setTimeout(() => this.stackToasts(), 10);
                    setTimeout(() => this.stackToasts(), 150);
                }
            }
        });
    },

    get positionClass() {
        const map = {
            'top-right':     'right-0 top-0 sm:mt-6 sm:mr-6',
            'top-left':      'left-0 top-0 sm:mt-6 sm:ml-6',
            'top-center':    'left-1/2 -translate-x-1/2 top-0 sm:mt-6',
            'top':           'left-1/2 -translate-x-1/2 top-0 sm:mt-6',
            'bottom-right':  'right-0 bottom-0 sm:mr-6 sm:mb-6',
            'bottom-left':   'left-0 bottom-0 sm:ml-6 sm:mb-6',
            'bottom-center': 'left-1/2 -translate-x-1/2 bottom-0 sm:mb-6',
            'bottom':        'left-1/2 -translate-x-1/2 bottom-0 sm:mb-6',
        };
        return map[this.position] || '';
    },

    get stackingAttr() {
        return this.expanded ? 'expanded' : 'default';
    },

    setHovered() { this.toastsHovered = true; },
    clearHovered() { this.toastsHovered = false; },
    handleSetLayout(event) { this.setLayout(event.detail); },
    handleBurnEvent(event) { this.burnToast(event.detail.id); },
    handleNotify(event) {
        window.dispatchEvent(new CustomEvent('toast-show', { detail: event.detail }));
    },

    initToast(toast) {
        const el = this.$el;
        const isBottom = this.position.includes('bottom');
        const child = el.firstElementChild;

        if (isBottom) {
            child.setAttribute('data-toast-position', 'bottom');
            child.classList.add('opacity-0', 'translate-y-full');
        } else {
            child.classList.add('opacity-0', '-translate-y-full');
        }

        setTimeout(() => {
            setTimeout(() => {
                child.classList.remove('opacity-0', isBottom ? 'translate-y-full' : '-translate-y-full');
                child.classList.add('opacity-100', 'translate-y-0');
                setTimeout(() => this.stackToasts(), 10);
            }, 5);
        }, 50);

        if (!toast.mustBeDismissed) {
            setTimeout(() => this.burnToast(toast.id), toast.timeout);
        }
    },

    showToast(event) {
        event.stopPropagation();
        const detail = event.detail
        let newPosition = detail.position || this.position || 'top-right';
        if (detail.position) this.position = newPosition;
        this.toasts.unshift({
            id: detail.id || 'toast-' + Date.now() + '-' + Math.random().toString(16).slice(2),
            html: detail.html,
            message: detail.message,
            description: detail.description,
            timeout: detail.timeout || 5000,
            dismissable: detail.dismissable !== undefined ? detail.dismissable : true,
            mustBeDismissed: detail.mustBeDismissed || false,
            type: detail.type || 'default',
            padHtml: detail.padHtml !== undefined ? detail.padHtml : true,
            position: newPosition,
        });
        this.$nextTick(() => this.stackToasts());
    },

    setLayout(detail) {
        this.layout = detail.layout;
        this.expanded = detail.layout === 'expanded';
        this.stackToasts();
    },

    deleteToastWithId(id){
        for(let i = 0; i < this.toasts.length; i++){
            if(this.toasts[i].id === id){
                this.toasts.splice(i, 1);
                break;
            }
        }
        // Use requestAnimationFrame for smoother DOM updates
        requestAnimationFrame(() => {
            this.$nextTick(() => this.stackToasts());
        });
    },

    resetElementStyles(el) {
        el.style.top = ''; el.style.bottom = '';
        el.style.transform = ''; el.style.opacity = '';
        el.style.zIndex = '';
    },

    getToastWithId(id){
        for(let i = 0; i < this.toasts.length; i++){
            if(this.toasts[i].id === id){
                return this.toasts[i];
            }
        }
        return null; // Return null if not found
    },

    stackToasts(){
        requestAnimationFrame(() => {
            this.positionToasts();
            this.calculateHeightOfToastsContainer();
        });
    },

    burnToast(id) {
        const toast = this.toasts.find(t => t.id === id);
        if (!toast || toast.isRemoving) return;

        toast.isRemoving = true;
        const el = document.getElementById(id);

        if (el) {
            el.style.pointerEvents = 'none';
            if (el.firstElementChild) {
                el.firstElementChild.classList.add('opacity-0');
                const shift = this.position.includes('bottom') ? 'translate-y-4' : '-translate-y-4';
                el.firstElementChild.classList.add(shift);
            }
        }

        this.stackToasts();

        setTimeout(() => {
            this.toasts = this.toasts.filter(t => t.id !== id);
            this.stackToasts();
        }, 300);
    },

    dismissAll() {
        // Filter out ones already leaving
        const activeToasts = this.toasts.filter(t => !t.isRemoving);

        activeToasts.reverse().forEach((toast, index) => {
            setTimeout(() => {
                this.burnToast(toast.id);
            }, index * 50);
        });
    },

    positionToasts() {
        const activeToasts = this.toasts.filter(t => !t.isRemoving);
        if (activeToasts.length === 0) return;

        let cumulativeHeight = 0;

        // Sort or loop through all toasts to ensure DOM order doesn't break logic
        this.toasts.forEach((toast) => {
            const el = document.getElementById(toast.id);
            if (!el) return;

            if (toast.isRemoving) {
                el.style.zIndex = 0;
                el.style.pointerEvents = 'none';
                return;
            }

            const activeIndex = activeToasts.indexOf(toast);
            if (activeIndex === -1) return;

            this.resetElementStyles(el);
            el.style.zIndex = 100 - activeIndex;

            if (this.expanded) {
                el.style.opacity = '1';
                el.style.transform = 'scale(1)';

                const targetPos = this.position.includes('bottom') ? 'bottom' : 'top';
                el.style[targetPos] = `${cumulativeHeight}px`;

                // The fix: fallback to a default if offsetHeight is zero (newly injected)
                const h = el.offsetHeight || 60;
                cumulativeHeight += h + this.paddingBetweenToasts;
            } else {
                const visualIndex = Math.min(activeIndex, 3);
                el.style.transform = `scale(${1 - visualIndex * 0.05})`;
                el.style.opacity = activeIndex > 2 ? '0' : '1';

                const offset = visualIndex * 12;
                if (this.position.includes('bottom')) {
                    el.style.bottom = '0px';
                    el.style.transform += ` translateY(-${offset}px)`;
                } else {
                    el.style.top = '0px';
                    el.style.transform += ` translateY(${offset}px)`;
                }
            }
        });
    },

    calculateHeightOfToastsContainer() {
        const activeToasts = this.toasts.filter(t => !t.isRemoving);
        if (activeToasts.length === 0) {
            this.$el.style.height = '0px';
            return;
        }

        if (this.expanded) {
            let totalHeight = 0;
            activeToasts.forEach(t => {
                const el = document.getElementById(t.id);
                if (el) totalHeight += (el.offsetHeight || 60) + this.paddingBetweenToasts;
            });
            this.$el.style.height = `${totalHeight}px`;
        } else {
            const firstEl = document.getElementById(activeToasts[0].id);
            this.$el.style.height = firstEl ? `${firstEl.offsetHeight}px` : '0px';
        }
    },
    alignBottom(element1, element2) {
        let top1 = element1.offsetTop;
        let height1 = element1.offsetHeight;
        let height2 = element2.offsetHeight;
        let top2 = top1 + (height1 - height2);
        element2.style.top = top2 + 'px';
    },

    resetBottom(){ this.toasts.forEach(t => { const e = document.getElementById(t.id); if(e) e.style.bottom = '0px'; })} ,
    resetTop(){ this.toasts.forEach(t => { const e = document.getElementById(t.id); if(e) e.style.top = '0px'; })}
});
