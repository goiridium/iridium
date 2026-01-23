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
                    setTimeout(() => {
                        this.stackToasts();
                    }, 10);
                    setTimeout(() => {
                        this.stackToasts();
                    }, 100);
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
        if (!el) return;
        el.style.top = '';
        el.style.bottom = '';
        el.style.scale = '';
        el.style.transform = '';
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
        this.positionToasts();
        this.calculateHeightOfToastsContainer();

        // Single delayed recalculation
        setTimeout(() => {
            this.calculateHeightOfToastsContainer();
        }, 300);
    },

    burnToast(id) {
        const toast = this.getToastWithId(id);
        if (!toast || toast.isRemoving) return;

        // Mark as removing immediately so positionToasts ignores it
        toast.isRemoving = true;

        const el = document.getElementById(id);
        if (el && el.firstElementChild) {
            el.firstElementChild.classList.replace('opacity-100', 'opacity-0');
            if (this.toasts.length === 1 && !this.toastsHovered) {
                const shift = this.position.includes('bottom') ? 'translate-y-full' : '-translate-y-full';
                el.firstElementChild.classList.add(shift);
            }
        }

        // Recalculate layout immediately so others slide into place smoothly
        this.stackToasts();

        setTimeout(() => {
            this.deleteToastWithId(id);
        }, 300);
    },

    positionToasts() {
        if (this.toasts.length === 0) return;

        let cumulativeHeight = 0;
        // Only calculate positions for toasts that aren't being removed
        const activeToasts = this.toasts.filter(t => !t.isRemoving);

        this.toasts.forEach((toast) => {
            const el = document.getElementById(toast.id);
            if (!el) return;

            if (toast.isRemoving) {
                // Let it stay where it was but fade it out
                el.style.zIndex = 0;
                el.style.pointerEvents = 'none';
                return;
            }

            // Find the index relative to active toasts only
            const activeIndex = activeToasts.indexOf(toast);
            this.resetElementStyles(el);
            el.style.zIndex = 100 - activeIndex;

            if (this.expanded) {
                el.style.opacity = '1';
                el.style.scale = '1';

                if (this.position.includes('bottom')) {
                    el.style.bottom = `${cumulativeHeight}px`;
                } else {
                    el.style.top = `${cumulativeHeight}px`;
                }
                cumulativeHeight += el.getBoundingClientRect().height + this.paddingBetweenToasts;
            } else {
                const visualIndex = Math.min(activeIndex, 3);
                el.style.scale = 1 - (visualIndex * 0.05);
                el.style.opacity = activeIndex > 2 ? '0' : '1';

                const offset = visualIndex * 12;
                if (this.position.includes('bottom')) {
                    el.style.bottom = '0px';
                    el.style.transform = `translateY(-${offset}px)`;
                } else {
                    el.style.top = '0px';
                    el.style.transform = `translateY(${offset}px)`;
                }
            }
        });
    },

    calculateHeightOfToastsContainer() {
        this.$nextTick(() => {
            const activeToasts = this.toasts.filter(t => !t.isRemoving);
            if (activeToasts.length === 0) {
                this.$el.style.height = '0px';
                return;
            }

            if (this.expanded) {
                let totalHeight = 0;
                activeToasts.forEach(t => {
                    const el = document.getElementById(t.id);
                    if (el) totalHeight += el.offsetHeight + this.paddingBetweenToasts;
                });
                this.$el.style.height = `${totalHeight}px`;
            } else {
                const firstEl = document.getElementById(activeToasts[0].id);
                this.$el.style.height = firstEl ? `${firstEl.offsetHeight}px` : '0px';
            }
        });
    },
    alignBottom(element1, element2) {
        let top1 = element1.offsetTop;
        let height1 = element1.offsetHeight;
        let height2 = element2.offsetHeight;
        let top2 = top1 + (height1 - height2);
        element2.style.top = top2 + 'px';
    },

    resetBottom(){
        for(let i = 0; i < this.toasts.length; i++){
            const toastElement = document.getElementById(this.toasts[i].id);
            if(toastElement){
                toastElement.style.bottom = '0px';
            }
        }
    },

    resetTop(){
        for(let i = 0; i < this.toasts.length; i++){
            const toastElement = document.getElementById(this.toasts[i].id);
            if(toastElement){
                toastElement.style.top = '0px';
            }
        }
    },
});