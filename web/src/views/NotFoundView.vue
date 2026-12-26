<script setup lang="ts">
/**
 * NotFound (fix-one-shell C2): the catch-all renders through the ONE
 * TorResourceState — the missing resource here is the ADDRESS itself, so
 * the title/hint are explicit (no fetch, no status to derive from).
 * The state's title is the page's h1 (the h1 law: exactly one h1 per
 * page), and the links are the teal ways out.
 *
 * THE SECOND WAY OUT (openspec add-page-titles R11): the last project
 * this browser visited, on its dashboards, only while the loaded listing
 * still holds it, so it never leads to a second dead end.
 */
import { computed } from 'vue'
import TorResourceState from '@/components/ui/TorResourceState.vue'
import { useSpaceNav } from '@/lib/spaceNav'
import { usePrefsStore } from '@/stores/prefs'
import { useProjectsStore } from '@/stores/projects'

const projects = useProjectsStore()
const prefs = usePrefsStore()
const { projectParams } = useSpaceNav()

const last = computed(() => projects.items.find((p) => p.id === prefs.lastProject))
</script>

<template>
  <TorResourceState
    data-testid="not-found"
    title="Nothing at this address"
    hint="The link may be old or mistyped. Check the address, or go to your projects."
    back-label="Go to projects"
    :back-to="{ name: 'dashboard' }"
    :also-label="last ? `Go to ${last.name}` : ''"
    :also-to="last ? { name: 'dashboards', params: projectParams(last.id) } : undefined"
  />
</template>
