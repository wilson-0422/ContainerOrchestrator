function initDashboardCharts() {
    initCPUChart();
    initMemoryChart();
    initClusterResourceChart();
}

function initCPUChart() {
    var ctx = document.getElementById('cpuChart');
    if (!ctx) return;
    new Chart(ctx, {
        type: 'line',
        data: {
            labels: generateTimeLabels(24),
            datasets: [{
                label: '集群1 CPU',
                data: generateRandomData(24, 30, 80),
                borderColor: '#0d6efd',
                backgroundColor: 'rgba(13,110,253,0.1)',
                fill: true,
                tension: 0.4
            }, {
                label: '集群2 CPU',
                data: generateRandomData(24, 20, 70),
                borderColor: '#198754',
                backgroundColor: 'rgba(25,135,84,0.1)',
                fill: true,
                tension: 0.4
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: { position: 'top' }
            },
            scales: {
                y: { min: 0, max: 100, ticks: { callback: function(v) { return v + '%'; } } }
            }
        }
    });
}

function initMemoryChart() {
    var ctx = document.getElementById('memoryChart');
    if (!ctx) return;
    new Chart(ctx, {
        type: 'line',
        data: {
            labels: generateTimeLabels(24),
            datasets: [{
                label: '集群1 内存',
                data: generateRandomData(24, 30, 85),
                borderColor: '#6f42c1',
                backgroundColor: 'rgba(111,66,193,0.1)',
                fill: true,
                tension: 0.4
            }, {
                label: '集群2 内存',
                data: generateRandomData(24, 25, 75),
                borderColor: '#fd7e14',
                backgroundColor: 'rgba(253,126,20,0.1)',
                fill: true,
                tension: 0.4
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: { position: 'top' }
            },
            scales: {
                y: { min: 0, max: 100, ticks: { callback: function(v) { return v + '%'; } } }
            }
        }
    });
}

function initClusterResourceChart() {
    var ctx = document.getElementById('clusterResourceChart');
    if (!ctx) return;
    new Chart(ctx, {
        type: 'bar',
        data: {
            labels: ['生产-北京', '生产-上海', '测试集群', '开发集群'],
            datasets: [{
                label: 'CPU (核)',
                data: [64, 48, 24, 16],
                backgroundColor: 'rgba(13,110,253,0.7)'
            }, {
                label: '内存 (GB)',
                data: [256, 192, 96, 64],
                backgroundColor: 'rgba(25,135,84,0.7)'
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: { position: 'top' }
            }
        }
    });
}

function initMetricsChart() {
    var ctx = document.getElementById('metricsChart');
    if (!ctx) return;
    new Chart(ctx, {
        type: 'line',
        data: {
            labels: generateTimeLabels(48),
            datasets: [{
                label: 'CPU 使用率',
                data: generateRandomData(48, 25, 75),
                borderColor: '#0d6efd',
                tension: 0.3,
                fill: false
            }, {
                label: '内存使用率',
                data: generateRandomData(48, 30, 80),
                borderColor: '#198754',
                tension: 0.3,
                fill: false
            }, {
                label: '磁盘使用率',
                data: generateRandomData(48, 40, 70),
                borderColor: '#6f42c1',
                tension: 0.3,
                fill: false
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: { position: 'top' }
            },
            scales: {
                y: { min: 0, max: 100, ticks: { callback: function(v) { return v + '%'; } } }
            }
        }
    });
}

function generateTimeLabels(count) {
    var labels = [];
    var now = new Date();
    for (var i = count - 1; i >= 0; i--) {
        var t = new Date(now.getTime() - i * 30 * 60 * 1000);
        labels.push(t.getHours().toString().padStart(2, '0') + ':' + t.getMinutes().toString().padStart(2, '0'));
    }
    return labels;
}

function generateRandomData(count, min, max) {
    var data = [];
    for (var i = 0; i < count; i++) {
        data.push(Math.floor(min + Math.random() * (max - min)));
    }
    return data;
}