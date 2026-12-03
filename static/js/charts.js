// The chart bundle: Chart.js (MIT) with only the parts chart widgets use,
// loaded the first time a page has a chart (see utils/lazy_charts.js).
import {
    Chart,
    LineController,
    BarController,
    PieController,
    DoughnutController,
    PolarAreaController,
    RadarController,
    LineElement,
    PointElement,
    BarElement,
    ArcElement,
    CategoryScale,
    LinearScale,
    RadialLinearScale,
    Filler,
    Legend,
    Tooltip,
} from 'chart.js';
import { registerCharts } from './components/chart.js';

Chart.register(
    LineController, BarController, PieController, DoughnutController, PolarAreaController, RadarController,
    LineElement, PointElement, BarElement, ArcElement,
    CategoryScale, LinearScale, RadialLinearScale,
    Filler, Legend, Tooltip,
);

registerCharts(Chart);
