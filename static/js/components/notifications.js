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

    burnToast(id){
        const burnToast = this.getToastWithId(id);
        if(!burnToast) return; // Guard clause if toast already removed

        const burnToastElement = document.getElementById(id);
        if(!burnToastElement) return; // Guard clause if element doesn't exist

        const burnToastContent = burnToastElement.firstElementChild;
        if(!burnToastContent) return; // Guard clause for content element

        if(this.toasts.length === 1){
            if(this.layout === 'default'){
                this.expanded = false;
            }
            burnToastContent.classList.remove('translate-y-0');
            if(this.position.includes('bottom')){
                burnToastContent.classList.add('translate-y-full');
            } else {
                burnToastContent.classList.add('-translate-y-full');
            }
        }

        burnToastContent.classList.remove('opacity-100');
        burnToastContent.classList.add('opacity-0');
        console.log("toast removing classes");
        // Use a single timeout and ensure element still exists
        setTimeout(() => {
            if(document.getElementById(id)) {
                this.deleteToastWithId(id);
            }
        }, 300);
        this.stackToasts()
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

    positionToasts(){
        if(this.toasts.length === 0) return;

        const topToast = document.getElementById(this.toasts[0].id);
        if(!topToast) return; // Guard clause

        topToast.style.zIndex = 100;

        if(this.expanded){
            if(this.position.includes('bottom')){
                topToast.style.top = 'auto';
                topToast.style.bottom = '0px';
            } else {
                topToast.style.top = '0px';
            }
        }

        if(this.toasts.length === 1) return;

        const middleToast = document.getElementById(this.toasts[1].id);
        if(!middleToast) return;

        middleToast.style.zIndex = 90;

        if(this.expanded){
            const middleToastPosition = topToast.getBoundingClientRect().height + this.paddingBetweenToasts + 'px';
            if(this.position.includes('bottom')){
                middleToast.style.top = 'auto';
                middleToast.style.bottom = middleToastPosition;
            } else {
                middleToast.style.top = middleToastPosition;
            }
            middleToast.style.scale = '100%';
            middleToast.style.transform = 'translateY(0px)';
        } else {
            middleToast.style.scale = '94%';
            if(this.position.includes('bottom')){
                middleToast.style.transform = 'translateY(-16px)';
            } else {
                this.alignBottom(topToast, middleToast);
                middleToast.style.transform = 'translateY(16px)';
            }
        }

        if(this.toasts.length === 2) return;

        const bottomToast = document.getElementById(this.toasts[2].id);
        if(!bottomToast) return;

        bottomToast.style.zIndex = 80;

        if(this.expanded){
            const bottomToastPosition = topToast.getBoundingClientRect().height + this.paddingBetweenToasts + middleToast.getBoundingClientRect().height + this.paddingBetweenToasts + 'px';
            if(this.position.includes('bottom')){
                bottomToast.style.top = 'auto';
                bottomToast.style.bottom = bottomToastPosition;
            } else {
                bottomToast.style.top = bottomToastPosition;
            }
            bottomToast.style.scale = '100%';
            bottomToast.style.transform = 'translateY(0px)';
        } else {
            bottomToast.style.scale = '88%';
            if(this.position.includes('bottom')){
                bottomToast.style.transform = 'translateY(-32px)';
            } else {
                this.alignBottom(topToast, bottomToast);
                bottomToast.style.transform = 'translateY(32px)';
            }
        }

        if(this.toasts.length === 3) return;

        const burnToast = document.getElementById(this.toasts[3].id);
        if(!burnToast) return;

        burnToast.style.zIndex = 70;

        if(this.expanded){
            const burnToastPosition = topToast.getBoundingClientRect().height + this.paddingBetweenToasts + middleToast.getBoundingClientRect().height + this.paddingBetweenToasts + bottomToast.getBoundingClientRect().height + this.paddingBetweenToasts + 'px';
            if(this.position.includes('bottom')){
                burnToast.style.top = 'auto';
                burnToast.style.bottom = burnToastPosition;
            } else {
                burnToast.style.top = burnToastPosition;
            }
            burnToast.style.scale = '100%';
            burnToast.style.transform = 'translateY(0px)';
        } else {
            burnToast.style.scale = '82%';
            this.alignBottom(topToast, burnToast);
            burnToast.style.transform = 'translateY(48px)';
        }

        const burnToastContent = burnToast.firstElementChild;
        if(burnToastContent) {
            burnToastContent.classList.remove('opacity-100');
            burnToastContent.classList.add('opacity-0');
        }

        // Burn 🔥 (remove) last toast
        setTimeout(() => {
            if(this.toasts.length > 3) {
                this.toasts.pop();
            }
        }, 300);

        if(this.position.includes('bottom')){
            middleToast.style.top = 'auto';
        }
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

    calculateHeightOfToastsContainer(){
        if(this.toasts.length === 0){
            this.$el.style.height = '0px';
            return;
        }

        const lastToast = this.toasts[this.toasts.length - 1];
        const firstToast = this.toasts[0];

        const lastToastElement = document.getElementById(lastToast.id);
        const firstToastElement = document.getElementById(firstToast.id);

        if(!lastToastElement || !firstToastElement) return;

        const lastToastRectangle = lastToastElement.getBoundingClientRect();
        const firstToastRectangle = firstToastElement.getBoundingClientRect();

        if(this.toastsHovered){
            if(this.position.includes('bottom')){
                this.$el.style.height = ((firstToastRectangle.top + firstToastRectangle.height) - lastToastRectangle.top) + 'px';
            } else {
                this.$el.style.height = ((lastToastRectangle.top + lastToastRectangle.height) - firstToastRectangle.top) + 'px';
            }
        } else {
            this.$el.style.height = firstToastRectangle.height + 'px';
        }
    }
});