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

        if (el && el.firstElementChild) {
            el.firstElementChild.classList.add('opacity-0');
            const shift = this.position.includes('bottom') ? 'translate-y-4' : '-translate-y-4';
            el.firstElementChild.classList.add(shift);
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