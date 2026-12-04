<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/coupons/{{ coupon.id }}">Detail Kupon #{{ coupon.id }}</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/coupons">Kupon</a></li>
			<li class="breadcrumb-item active" aria-current="page">Detail Kupon #{{ coupon.id }}</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">
		Kode Kupon: <strong>{{ coupon.code }}</strong>&nbsp;
		<img src="/assets/image/bullet-{% if coupon.status == 1 %}green{% else %}red{% endif %}.png">
	</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	{{ partial('partials/tabs_coupon', ['coupon': coupon, 'expand': 'detail']) }}
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th><b>Discount</b></th>
				</tr>
			</thead>
			<tbody>
				<tr>
					<td>
						
						{% if coupon.discountType == 1 %}
							Rp. {{ coupon.priceDiscount | number_format }}
						{% else %}
							{{ coupon.priceDiscount }} %
						{% endif %}
						
					</td>
				</tr>
			</tbody>
		</table>
	</div>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th><b>Minimum Pembelian</b></th>
				</tr>
			</thead>
			<tbody>
				<tr>
					<td>Rp. {{ coupon.minimumPurchase | number_format }}</td>
				</tr>
			</tbody>
		</table>
	</div>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th><b>Masa Berlaku</b></th>
				</tr>
			</thead>
			<tbody>
				<tr>
					<td>{{ coupon.effectiveDateStart }} s/d {{ coupon.effectiveDateEnd }}</td>
				</tr>
			</tbody>
		</table>
	</div>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th><b>Cara Penggunaan</b></th>
				</tr>
			</thead>
			<tbody>
				<tr>
					<td>{{ coupon.usageType }}</td>
				</tr>
			</tbody>
		</table>
	</div>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th><b>Pemakaian Maksimal</b></th>
				</tr>
			</thead>
			<tbody>
				<tr>
					<td>{{ coupon.maximumUsage }} order</td>
				</tr>
			</tbody>
		</table>
	</div>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th><b>Deskripsi</b></th>
				</tr>
			</thead>
			<tbody>
				<tr>
					<td>{{ coupon.description | orElse('-') }}</td>
				</tr>
			</tbody>
		</table>
	</div>
	</div>
</div>
