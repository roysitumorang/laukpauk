<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0">Dashboard</h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a href="/admin" aria-label="Dashboard"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Dashboard</li>
		</ol>
	</nav>
</div>
{{ flashSession.output() }}
<div class="card mb-3">
	<div class="card-body">
		<h2 class="h5 mb-0">Selamat datang, {{ currentUser.name }}</h2>
	</div>
</div>
<div class="row g-3 mb-3">
	<div class="col-sm-6">
		<div class="card h-100">
			<div class="card-body d-flex align-items-center gap-3">
				<span class="stat-icon text-bg-success"><i class="fa-solid fa-money-bill-wave"></i></span>
				<div>
					<div class="small text-body-secondary">Total Profit</div>
					<div class="h4 mb-0">Rp. {{ totalProfit | number_format }}</div>
				</div>
			</div>
		</div>
	</div>
	<div class="col-sm-6">
		<div class="card h-100">
			<div class="card-body d-flex align-items-center gap-3">
				<span class="stat-icon text-bg-primary"><i class="fa-solid fa-cart-shopping"></i></span>
				<div>
					<div class="small text-body-secondary">Order Hari Ini</div>
					<div class="h4 mb-0">{{ todayOrders }}</div>
				</div>
			</div>
		</div>
	</div>
</div>
<div class="row g-3">
	<div class="col-xl-6">
		<div class="card h-100">
			<div class="card-header d-flex flex-wrap align-items-center justify-content-between gap-2">
				<h2 class="card-title h6 mb-0">Penjualan</h2>
				<select class="form-select form-select-sm w-auto" aria-label="Periode penjualan" data-chart-switch=".sales-chart">
					<option value="salesDaily" selected>Transaksi Harian</option>
					<option value="salesMonthly">Transaksi Bulanan</option>
					<option value="salesAnnual">Transaksi Tahunan</option>
				</select>
			</div>
			<div class="card-body">
				<div class="chart sales-chart" id="salesDaily" data-chart="bar" data-color="#0d6efd" data-points="{{ dailySales | escape_attr }}" aria-label="Transaksi harian"></div>
				<div class="chart sales-chart" id="salesMonthly" data-chart="bar" data-color="#198754" data-points="{{ monthlySales | escape_attr }}" aria-label="Transaksi bulanan" hidden></div>
				<div class="chart sales-chart" id="salesAnnual" data-chart="bar" data-color="#6f42c1" data-points="{{ annualSales | escape_attr }}" aria-label="Transaksi tahunan" hidden></div>
			</div>
		</div>
	</div>
	<div class="col-xl-6">
		<div class="card h-100">
			<div class="card-header">
				<h2 class="card-title h6 mb-0">Produk Terlaris</h2>
				<div class="small text-body-secondary">Jumlah terjual per bulan tahun ini.</div>
			</div>
			<div class="card-body">
				<div class="chart" data-chart="line" data-x="month" data-series="{{ bestSales | escape_attr }}" data-legend="bestSalesLegend" aria-label="Produk terlaris"></div>
				<div class="chart-legend" id="bestSalesLegend"></div>
			</div>
		</div>
	</div>
</div>
