<script setup lang="ts">
/**
 * NotFound (fix-one-shell C2): the catch-all renders through the ONE
 * TorResourceState — the missing resource here is the ADDRESS itself, so
 * the title/hint are explicit (no fetch, no status to derive from).
 * The state's title is the page's h1 (the h1 law: exactly one h1 per
 * page), and the back link is the teal verb ("Go to projects").
 */
import TorResourceState from '@/components/ui/TorResourceState.vue'
</script>

<template>
  <TorResourceState
    data-testid="not-found"
    title="Nothing at this address"
    hint="The link may be stale; the server serves the app shell for every path and the router could not match this one."
    back-label="Go to projects"
    :back-to="{ name: 'dashboard' }"
  />
</template>
