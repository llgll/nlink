<script setup>
import AuthForm from '../components/AuthForm.vue';
</script>

<template>
  <div class="min-h-screen flex flex-col max-w-md mx-auto relative shadow-2xl bg-background overflow-hidden">
    <header class="bg-surface border-b border-outline-variant h-12 flex items-center justify-between px-4 sticky top-0 z-50">
      <div class="flex items-center gap-2">
        <span class="material-symbols-outlined text-primary !text-[20px]">lan</span>
        <h1 class="text-[17px] font-black text-on-surface tracking-tight">NLink 管理端</h1>
      </div>
      <div class="flex items-center gap-3">
        <span class="text-[10px] font-black text-outline uppercase tracking-widest">v2.4.0</span>
      </div>
    </header>
    <AuthForm />
  </div>
</template>
