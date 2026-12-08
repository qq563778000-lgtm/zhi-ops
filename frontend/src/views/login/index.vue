<template>
    <div class="os-login-stage flex items-center justify-center min-h-screen relative overflow-hidden">
        <div class="absolute inset-0 bg-cover bg-center bg-no-repeat scale-105" :style="backgroundStyle"></div>
        <div class="os-login-scrim absolute inset-0" />
        <div
            v-if="externalLoginPending"
            v-loading="true"
            class="absolute inset-0 z-20 bg-slate-950/75 backdrop-blur-md"
            aria-busy="true"
        ></div>
        <div
            v-show="!externalLoginPending"
            :style="{ opacity: backgroundOpacity, width: containerWidth, height: containerHeight }"
            class="os-login-card relative z-10 rounded-3xl flex overflow-hidden max-w-[calc(100vw-24px)]"
            id="login-container"
        >
            <div class="grid items-stretch w-full" :style="loginGridStyle">
                <div
                    v-if="showLogo"
                    class="os-login-media relative flex justify-center overflow-hidden"
                    :style="{ height: containerHeight }"
                    :aria-busy="imageStatus === 'loading'"
                >
                    <div class="os-login-badge">
                        <span class="os-login-orb" />
                        <span>ZhiOS Desktop</span>
                    </div>
                    <Transition name="login-image-placeholder">
                        <div
                            v-if="imageStatus !== 'loaded'"
                            class="absolute inset-0 flex flex-col items-center justify-center gap-2 px-8 text-center"
                            role="status"
                        >
                            <el-icon
                                class="login-image-loading"
                                :class="{ 'is-loading': imageStatus === 'loading' }"
                                :size="18"
                                color="var(--el-text-color-placeholder)"
                                aria-hidden="true"
                            >
                                <Loading v-if="imageStatus === 'loading'" />
                                <Picture v-else />
                            </el-icon>
                            <template v-if="imageStatus === 'error'">
                                <span class="text-sm text-[var(--el-text-color-secondary)]">
                                    {{ $t('commons.login.imageLoadError') }}
                                </span>
                                <span class="text-xs text-[var(--el-text-color-placeholder)] max-w-80">
                                    {{ $t('commons.login.imageLoadErrorHint') }}
                                </span>
                            </template>
                        </div>
                    </Transition>
                    <img
                        v-if="loginImageSrc"
                        :src="loginImageSrc"
                        :style="{ opacity: imageStatus === 'loaded' ? 1 : 0 }"
                        class="login-image relative max-w-full max-h-full object-cover bg-cover bg-center"
                        alt="Zhi运维平台"
                        @load="onImgLoad"
                        @error="imageStatus = 'error'"
                    />
                </div>
                <div :class="loginFormClass" class="os-login-form-pane">
                    <LoginForm
                        ref="loginRef"
                        @external-login-ready="externalLoginPending = false"
                        @theme-ready="loadImages"
                    ></LoginForm>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import LoginForm from './components/login-form.vue';
import { ref, onMounted } from 'vue';
import { Loading, Picture } from '@element-plus/icons-vue';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { hasExternalLoginTicket } from '@/utils/external-login';
defineOptions({ name: 'Login' });
const { entrance, isEnterprise, themeConfig } = useGlobalStore();
const backgroundOpacity = ref(1);
const defaultLoginImage = new URL('@/assets/images/zhi-login.svg', import.meta.url).href;
const defaultEnterpriseLoginImage = new URL('@/assets/images/zhi-login.svg', import.meta.url).href;
const defaultLoginBgImage = new URL('@/assets/images/zhi-login-bg.svg', import.meta.url).href;
const loginImageSrc = ref('');
const backgroundStyle = ref<{ backgroundImage?: string; backgroundColor?: string }>({});
const imageStatus = ref<'loading' | 'loaded' | 'error'>('loading');
const currentDefaultLoginImage = computed(() => (isEnterprise.value ? defaultEnterpriseLoginImage : defaultLoginImage));

const externalLoginPending = ref(hasExternalLoginTicket());

function onImgLoad() {
    imageStatus.value = 'loaded';
}
const mySafetyCode = defineProps({
    code: {
        type: String,
        default: '',
    },
});

const getStatus = async () => {
    let code = mySafetyCode.code;
    if (code != '') {
        entrance.value = code;
    }
};

const loadImages = () => {
    const { loginImage, loginBackground, loginBgType } = themeConfig.value;
    imageStatus.value = 'loading';
    loginImageSrc.value =
        loginImage === 'loginImage'
            ? `/api/v2/images/loginImage?t=${Date.now()}`
            : loginImage || currentDefaultLoginImage.value;
    if (loginBgType === 'color') {
        backgroundStyle.value = {
            backgroundColor: loginBackground,
        };
        return;
    }
    let url = defaultLoginBgImage;
    if (loginBgType === 'image' && loginBackground) {
        url =
            loginBackground === 'loginBackground' ? `/api/v2/images/loginBackground?t=${Date.now()}` : loginBackground;
    }
    const img = new Image();
    img.onload = () => {
        backgroundStyle.value = {
            backgroundImage: `url(${url})`,
        };
    };
    img.onerror = () => {
        backgroundStyle.value = {
            backgroundImage: `url(${defaultLoginBgImage})`,
        };
    };
    img.src = url;
};

onMounted(getStatus);

const FIXED_WIDTH = 1000;
const FIXED_HEIGHT = 430;
const useWindowSize = () => {
    const width = ref(window.innerWidth);
    const height = ref(window.innerHeight);

    const updateSize = () => {
        width.value = window.innerWidth;
        height.value = window.innerHeight;
    };

    onMounted(() => window.addEventListener('resize', updateSize));
    onUnmounted(() => window.removeEventListener('resize', updateSize));

    return { width, height };
};
const { width } = useWindowSize();
const showLogo = computed(() => width.value >= FIXED_WIDTH);
const containerWidth = computed(() => `${FIXED_WIDTH}px`);
const containerHeight = computed(() => `${FIXED_HEIGHT}px`);
const loginGridStyle = computed(() => ({
    gridTemplateColumns: showLogo.value ? 'repeat(2, minmax(0, 1fr))' : 'minmax(0, 1fr)',
}));
const loginFormClass = computed(() => {
    return showLogo.value
        ? 'flex items-center justify-center p-4 min-w-0'
        : 'flex items-center justify-center p-4 w-full min-w-0';
});
</script>

<style scoped lang="scss">
.os-login-stage {
    background:
        radial-gradient(920px 580px at 18% 20%, rgba(20, 184, 166, 0.34) 0%, transparent 60%),
        radial-gradient(820px 540px at 84% 76%, rgba(56, 189, 248, 0.25) 0%, transparent 60%),
        linear-gradient(150deg, #060b14 0%, #0d172a 55%, #07101c 100%);
}

.os-login-scrim {
    background: radial-gradient(circle at 50% 45%, rgba(6, 11, 20, 0.12) 0%, rgba(4, 8, 16, 0.52) 100%);
    backdrop-filter: blur(8px);
}

.os-login-card {
    background: rgba(255, 255, 255, 0.9);
    border: 1px solid rgba(255, 255, 255, 0.45);
    box-shadow:
        0 30px 72px -18px rgba(2, 6, 23, 0.56),
        inset 0 1px 0 rgba(255, 255, 255, 0.72);
    backdrop-filter: blur(22px) saturate(150%);
    -webkit-backdrop-filter: blur(22px) saturate(150%);
}

.os-login-media {
    background: linear-gradient(155deg, rgba(15, 23, 42, 0.92) 0%, rgba(13, 148, 136, 0.22) 100%);
}

.os-login-badge {
    position: absolute;
    top: 16px;
    left: 18px;
    z-index: 3;
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 5px 11px;
    border-radius: 999px;
    background: rgba(15, 23, 42, 0.64);
    border: 1px solid rgba(255, 255, 255, 0.16);
    color: #f8fafc;
    font-size: 12px;
    font-weight: 600;
    backdrop-filter: blur(12px);
}

.os-login-orb {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: linear-gradient(135deg, #2dd4bf, #38bdf8);
    box-shadow: 0 0 8px rgba(45, 212, 191, 0.8);
}

.os-login-form-pane {
    background: rgba(255, 255, 255, 0.88);
}

.login-image {
    transition: opacity 200ms ease;
}

.login-image-loading {
    opacity: 0.5;
}

.login-image-placeholder-leave-active {
    transition: opacity 200ms ease;
}

.login-image-placeholder-leave-to {
    opacity: 0;
}

@media (prefers-reduced-motion: reduce) {
    .login-image,
    .login-image-placeholder-leave-active {
        transition: none;
    }

    .login-image-loading {
        animation: none;
    }
}
</style>
