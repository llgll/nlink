<script setup>
defineProps({
    rule: {
        type: Object,
        required: true,
    },
});

const emit = defineEmits(["delete"]);
</script>

<template>
    <div
        class="bg-white border border-outline-variant rounded-xl p-4 flex items-center relative active:bg-surface-container-low transition-colors shadow-sm group cursor-pointer"
    >
        <div
            class="w-10 h-10 rounded-full flex items-center justify-center mr-4 shrink-0"
            :class="
                rule.status === 'active'
                    ? 'bg-primary-fixed text-primary'
                    : 'bg-surface-container text-outline'
            "
        >
            <span class="material-symbols-outlined">sync_alt</span>
        </div>
        <div class="flex-grow min-w-0">
            <div class="flex justify-between items-center mb-1.5">
                <span class="font-bold text-sm truncate pr-2">{{
                    rule.name
                }}</span>
                <span
                    class="text-[10px] px-1.5 py-0.5 rounded-full font-bold"
                    :class="
                        rule.protocol === 'TCP'
                            ? 'bg-secondary-container text-on-secondary-container'
                            : 'bg-primary-container text-white'
                    "
                >
                    {{ rule.protocol }}
                </span>
            </div>
            <div class="flex items-center gap-2 text-outline text-xs">
                <div class="flex items-center gap-1 font-mono">
                    <span class="material-symbols-outlined !text-[14px]"
                        >login</span
                    >
                    {{ rule.localPort || rule.port }}
                </div>
                <span class="material-symbols-outlined !text-[12px]"
                    >arrow_forward</span
                >
                <div class="flex items-center gap-1 font-mono truncate">
                    <span class="material-symbols-outlined !text-[14px]"
                        >dns</span
                    >
                    {{ rule.targetIp || rule.target_ip }}:{{
                        rule.targetPort || rule.target_port
                    }}
                </div>
            </div>
        </div>
        <button
            @click.stop="emit('delete', rule.rule_code || rule.id)"
            class="ml-4 text-error opacity-0 group-hover:opacity-100 transition-opacity p-2"
        >
            <span class="material-symbols-outlined !text-xl">delete</span>
        </button>
        <span class="material-symbols-outlined text-outline-variant ml-2"
            >chevron_right</span
        >
    </div>
</template>
