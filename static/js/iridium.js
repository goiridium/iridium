// First: storage that throws must not stop Alpine from loading.
import './utils/storage_guard.js';
import Alpine from "alpinejs";
import htmx from 'htmx.org';
import { init } from "./iridium.core.js";

init(Alpine, htmx);
Alpine.start();