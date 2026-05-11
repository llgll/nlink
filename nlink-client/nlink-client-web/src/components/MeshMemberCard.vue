<script setup>
defineProps({
    member: {
        type: Object,
        required: true,
    },
});
</script>

<template>
    <div
        class="bg-white border border-outline-variant rounded-xl p-4 flex items-center gap-4 active:bg-surface-container-low transition-colors cursor-pointer"
    >
        <div
            class="w-10 h-10 rounded-lg bg-surface-container-high flex items-center justify-center text-outline"
        >
            <span class="material-symbols-outlined">{{
                member.icon || "laptop"
            }}</span>
        </div>
        <div class="flex-1 min-w-0">
            <div class="flex items-center justify-between">
                <h4 class="font-bold text-sm truncate">{{ member.name }}</h4>
                <span
                    class="text-[10px] font-bold flex items-center gap-1"
                    :class="
                        member.status === 'ONLINE'
                            ? 'text-secondary'
                            : 'text-outline'
                    "
                >
                    <span
                        class="w-1.5 h-1.5 rounded-full"
                        :class="
                            member.status === 'ONLINE'
                                ? 'bg-secondary'
                                : 'bg-outline'
                        "
                    ></span>
                    {{ member.status === "ONLINE" ? "在线" : "离线" }}
                </span>
            </div>
            <p class="font-mono text-xs text-outline mt-0.5">
                {{ member.virtualIp }}
            </p>
        </div>
        <span class="material-symbols-outlined text-outline-variant"
            >chevron_right</span
        >
    </div>
</template>
