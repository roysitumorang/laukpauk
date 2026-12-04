<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/coupons">Kupon Member</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Kupon</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Kupon</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<p style="margin-left:5px"><i class="fa-solid fa-square-plus"></i>&nbsp;<a href="/coupons/create">Tambah Kupon</a></p>
	<form method="GET" action="/coupons">
		<div class="mb-3">
			<b>Cari berdasarkan :</b>
			<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Kode Kupon">
			<b>Status :</b>
			<select class="form-select" name="status">
				<option value="">All</option>
				{% for key, value in status %}
				<option value="{{ key }}"{% if currentStatus === key %} selected{% endif %}>{{ value }}</option>
				{% endfor %}
			</select>
			<button type="submit" class="btn btn-primary">CARI</button>
		</div>
	</form>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th width="25"><b>No</b></th>
					<th><b>Kupon</b></th>
					<th><b>Diskon</b></th>
					<th><b>Masa Berlaku</b></th>
					<th><b>#</b></th>
				</tr>
			</thead>
			<tbody>
			{% for coupon in coupons %}
				<tr>
					<td>{{ coupon.rank }}</td>
					<td>
						<strong><a href="/coupons/{{ coupon.id }}">{{ coupon.code }}</a></strong>&nbsp;
						<img src="/assets/image/bullet-{% if coupon.status == 1 %}green{% else %}red{% endif %}.png"><br>
						{{ coupon.multipleUse }}
						<br><br>
						Min. Pembelian: Rp. {{ number_format(coupon.minimumPurchase) }}
					</td>
					<td>
						<span class="fs-5">
							{% if coupon.discountType == 1 %}
							Rp. {{ number_format(coupon.priceDiscount) }}
							{% else %}
							{{ coupon.priceDiscount }} %
							{% endif %}
						</span>
					</td>
					<td>{{ coupon.effectiveDateStart }} s/d {{ coupon.effectiveDateEnd }}</td>
					<td>
						<a href="/coupons/{{ coupon.id }}/update" title="Ubah"><i class="fa-solid fa-pen-to-square fa-2x"></i></a>
					</td>
				</tr>
			{% elsefor %}
				<tr>
					<td colspan="5"><i>Belum ada kupon</i></td>
				</tr>
			{% endfor %}
			</tbody>
		</table>
	</div>
	{% if page.last > 1 %}
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == page.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/coupons{% if i > 1%}/index/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
