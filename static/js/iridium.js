import Alpine from "alpinejs";
import htmx from 'htmx.org';
import { init } from "./iridium.core.js";

init(Alpine, htmx);
Alpine.start();