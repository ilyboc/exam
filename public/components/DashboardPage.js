import { API } from "../services/API.js";

const template = document.createElement('template');
template.id = "template-home";
template.innerHTML = `
    <div class="page-layout">
        <side-menu></side-menu>
        <section id="analytics-dashboard" class="main-content">
            <h2>Analytics Dashboard</h2>

            <div class="analytics-container">
                <div class="analytics-card">
                    <h3>Daily Active Users by Minutes</h3>
                    <canvas id="dau-chart" width="800" height="400"></canvas>
                </div>

                <div class="analytics-card">
                    <h3>Access Log (Last 100 Entries)</h3>
                    <div class="log-controls">
                        <button id="refresh-logs">Refresh Data</button>
                        <span id="log-count">Total logs: 0</span>
                    </div>
                    <div id="access-log-table">
                        <table>
                            <thead>
                                <tr>
                                    <th>Time</th>
                                    <th>Minute</th>
                                    <th>Path</th>
                                    <th>User Agent</th>
                                </tr>
                            </thead>
                            <tbody id="access-log-body">
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>
        </section>
    </div>
`;

export class HomePage extends HTMLElement {  // <home-page>

    constructor() {
        super();
        this.accessLogs = [];
        this.chartData = [];
        this.chart = null;
    }

    async fetchAnalyticsData() {
        try {
            const data = await API.getAnalytics();

            if (data && data.logs) {
                // Convert timestamp strings to Date objects
                this.accessLogs = data.logs.map(log => ({
                    ...log,
                    timestamp: new Date(log.timestamp)
                }));

                this.chartData = data.chartData || [];

                this.renderAccessLogs();
                this.renderDAUChart();

                // Update total count
                const countEl = document.getElementById('log-count');
                if (countEl) {
                    countEl.textContent = `Total logs: ${data.totalLogs || this.accessLogs.length}`;
                }
            }
        } catch (error) {
            console.error('Failed to fetch analytics data:', error);

            // Show error message
            const tbody = document.getElementById('access-log-body');
            if (tbody) {
                tbody.innerHTML = '<tr><td colspan="4" style="text-align: center; color: var(--secondaryColor);">Failed to load analytics data</td></tr>';
            }
        }
    }

    renderAccessLogs() {
        const tbody = document.getElementById('access-log-body');
        if (!tbody) return;

        tbody.innerHTML = '';

        if (this.accessLogs.length === 0) {
            tbody.innerHTML = '<tr><td colspan="4" style="text-align: center; color: var(--secondaryColor);">No logs available</td></tr>';
            return;
        }

        // Show first 50 logs (already sorted by backend)
        const logsToShow = this.accessLogs.slice(0, 50);

        logsToShow.forEach(log => {
            const tr = document.createElement('tr');
            const time = log.timestamp.toLocaleTimeString();
            const minute = log.timestamp.toLocaleTimeString('en-US', {
                hour: '2-digit',
                minute: '2-digit'
            });

            // Truncate user agent and path for display
            const displayPath = log.path.length > 40 ? log.path.substring(0, 40) + '...' : log.path;
            const displayUserAgent = log.userAgent.length > 50 ? log.userAgent.substring(0, 50) + '...' : log.userAgent;

            tr.innerHTML = `
                <td>${time}</td>
                <td>${minute}</td>
                <td>${displayPath}</td>
                <td>${displayUserAgent}</td>
            `;
            tbody.appendChild(tr);
        });
    }

    renderDAUChart() {
        const canvas = document.getElementById('dau-chart');
        if (!canvas) return;

        const ctx = canvas.getContext('2d');

        // Use chart data from API
        if (this.chartData && this.chartData.length > 0) {
            const labels = this.chartData.map(d => d.label);
            const data = this.chartData.map(d => d.value);
            this.drawChart(ctx, canvas, labels, data);
        } else {
            // Show empty chart if no data
            this.drawChart(ctx, canvas, [], []);
        }
    }

    drawChart(ctx, canvas, labels, data) {
        const width = canvas.width;
        const height = canvas.height;
        const padding = 60;
        const chartWidth = width - padding * 2;
        const chartHeight = height - padding * 2;

        // Clear canvas
        ctx.clearRect(0, 0, width, height);

        // Find max value for scaling
        const maxValue = Math.max(...data, 1);

        // Draw background
        ctx.fillStyle = '#f9f9f9';
        ctx.fillRect(padding, padding, chartWidth, chartHeight);

        // Draw grid lines
        ctx.strokeStyle = '#e0e0e0';
        ctx.lineWidth = 1;

        for (let i = 0; i <= 5; i++) {
            const y = padding + (chartHeight / 5) * i;
            ctx.beginPath();
            ctx.moveTo(padding, y);
            ctx.lineTo(width - padding, y);
            ctx.stroke();

            // Y-axis labels
            const value = Math.round(maxValue - (maxValue / 5) * i);
            ctx.fillStyle = '#666';
            ctx.font = '12px sans-serif';
            ctx.textAlign = 'right';
            ctx.fillText(value.toString(), padding - 10, y + 4);
        }

        // Draw line chart
        ctx.strokeStyle = '#2196F3';
        ctx.lineWidth = 2;
        ctx.beginPath();

        data.forEach((value, index) => {
            const x = padding + (chartWidth / (data.length - 1)) * index;
            const y = padding + chartHeight - (value / maxValue) * chartHeight;

            if (index === 0) {
                ctx.moveTo(x, y);
            } else {
                ctx.lineTo(x, y);
            }
        });
        ctx.stroke();

        // Draw data points
        ctx.fillStyle = '#2196F3';
        data.forEach((value, index) => {
            const x = padding + (chartWidth / (data.length - 1)) * index;
            const y = padding + chartHeight - (value / maxValue) * chartHeight;

            ctx.beginPath();
            ctx.arc(x, y, 3, 0, Math.PI * 2);
            ctx.fill();
        });

        // Draw X-axis labels (show every 10th minute)
        ctx.fillStyle = '#666';
        ctx.font = '10px sans-serif';
        ctx.textAlign = 'center';
        labels.forEach((label, index) => {
            if (index % 10 === 0) {
                const x = padding + (chartWidth / (data.length - 1)) * index;
                ctx.fillText(label, x, height - padding + 20);
            }
        });

        // Chart title
        ctx.fillStyle = '#333';
        ctx.font = 'bold 14px sans-serif';
        ctx.textAlign = 'center';
        ctx.fillText('Active Users per Minute (Last Hour)', width / 2, 30);
    }

    async render() {
        // Fetch real analytics data from API
        await this.fetchAnalyticsData();
    }

    connectedCallback() {
        this.appendChild(template.content.cloneNode(true));

        // Add refresh button listener
        const refreshBtn = this.querySelector("#refresh-logs");
        if (refreshBtn) {
            refreshBtn.addEventListener("click", () => {
                this.fetchAnalyticsData();
            });
        }

        this.render();
    }
}

customElements.define("home-page", HomePage);