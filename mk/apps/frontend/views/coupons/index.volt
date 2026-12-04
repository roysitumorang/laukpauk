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
		<table class="table table-striped">
			<tr>
				<td>
					<b>Cari berdasarkan :</b>
					<input type="text" name="keyword" value="{{ keyword }}" size="30" placeholder="Kode Kupon">
					<b>Status :</b>
					<select name="status">
						<option value="">All</option>
						{% for key, value in status %}
						<option value="{{ key }}"{% if currentStatus === key %} selected{% endif %}>{{ value }}</option>
						{% endfor %}
					</select>
					<button type="submit" class="btn btn-info">CARI</button>
				</td>
			</tr>
		</table>
	</form>
	<table class="table table-striped">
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
					<font size="4" color="#006bb3"><strong><a href="/coupons/{{ coupon.id }}">{{ coupon.code }}</a></strong></font>&nbsp;
					<img src="/assets/image/bullet-{% if coupon.status == 1 %}green{% else %}red{% endif %}.png" border="0"><br>
					{{ coupon.multipleUse }}
					<br><br>
					Min. Pembelian: Rp. {{ number_format(coupon.minimumPurchase) }}
				</td>
				<td>
					<font size="4">
						{% if coupon.discountType == 1 %}
						Rp. {{ number_format(coupon.priceDiscount) }}
						{% else %}
						{{ coupon.priceDiscount }} %
						{% endif %}
					</font>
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
	{% if page.last > 1 %}
	<div class="weepaging">
		<p>
			<b>Halaman:</b>&nbsp;&nbsp;
			{% for i in pages %}
				{% if i == page.current %}
				<b>{{ i }}</b>
				{% else %}
				<a href="/coupons{% if i > 1%}/index/page:{{ i }}{% endif %}">{{ i }}</a>
				{% endif %}
			{% endfor %}
		</p>
	</div>
	{% endif %}
	</div>
</div>
