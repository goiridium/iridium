// First: storage that throws must not stop Alpine from loading.
import './utils/storage_guard.js';
import Alpine from "alpinejs";
import htmx from 'htmx.org';
import { init } from "./iridium.core.js";
import { startAlpine } from './utils/alpine_start.js';

init(Alpine, htmx);
startAlpine(Alpine, htmx);
