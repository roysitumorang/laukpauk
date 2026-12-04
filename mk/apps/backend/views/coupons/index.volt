<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/coupons">Kupon</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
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
	{{ tag.form(['action': '/admin/coupons/index', 'method': 'GET', 'id': 'search']) }}
		<div class="mb-3">
			<b>Cari berdasarkan :</b>
			{{ tag.inputText('keyword', keyword, ['class': 'form-control', 'placeholder': 'Kode Kupon']) }}
			<b>Status :</b>
			{{ tag.selectField('status', couponStatus, currentStatus, ['class': 'form-select'], null, '- semua -') }}
			<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> CARI</button>
			<a type="button" href="/admin/coupons/create" class="btn btn-primary"><i class="fa-solid fa-square-plus"></i> Tambah Kupon</a>
		</div>
	{{ tag.close('form') }}
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th width="25">No</th>
					<th>Kode</th>
					<th>Diskon</th>
					<th>Masa Berlaku</th>
					<th>Pemakaian</th>
					<th colspan="2">#</th>
				</tr>
			</thead>
			<tbody>
			{% for coupon in coupons %}
				<tr>
					<td>{{ coupon.rank }}</td>
					<td>
						<span style="color:#006bb3"><strong><a href="/admin/coupons/{{ coupon.id }}"{% if coupon.expiryDate <= currentDate %} style="text-decoration:line-through"{% endif %}>{{ coupon.code }}</a></strong></span>
						<br>
						{{ coupon.multipleUse }}
						<br>
						Pemakaian Maksimal : {{ coupon.maximumUsage | number_format }} order
						<br>
						Pembelian Minimal : Rp. {{ coupon.minimumPurchase | number_format }}
						{% if coupon.minimumVersion %}
						<br>
						Versi Aplikasi Minimal : {{ coupon.minimumVersion }}
						{% endif %}
					</td>
					<td>
						{% if coupon.discountType == 1 %}
							Rp. {{ coupon.priceDiscount | number_format }}
						{% else %}
							{{ coupon.priceDiscount }} %
						{% endif %}
					</td>
					<td>{{ coupon.effectiveDateStart }} - {{ coupon.effectiveDateEnd }}</td>
					<td>{% if coupon.totalUsage %}{{ coupon.totalUsage | number_format }}{% else %}-{% endif %}</td>
					<td>
						{% if coupon.expiryDate > currentDate %}<a href="javascript:void(0)" class="status" data-id="{{ coupon.id }}">{% endif %}
							<i class="fa-solid fa-eye{% if !coupon.status or coupon.expiryDate <= currentDate %}-slash{% endif %} fa-2x"></i>
						{% if coupon.expiryDate > currentDate %}</a>{% endif %}
					</td>
					<td>
						<a href="/admin/coupons/{{ coupon.id }}/update" title="Ubah"><i class="fa-solid fa-pen-to-square fa-2x"></i></a>
					</td>
				</tr>
			{% elsefor %}
				<tr>
					<td colspan="7"><i>Belum ada kupon</i></td>
				</tr>
			{% endfor %}
			</tbody>
		</table>
	</div>
	{% if pagination.last > 1 %}
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == pagination.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/admin/coupons/index{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if currentStatus %}/status:{{ currentStatus }}{% endif %}{% if i > 1%}/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
<script>
	document.querySelectorAll('.status').forEach(link => {
		link.addEventListener('click', event => {
			let form = document.createElement('form'), input = document.createElement('input');
			event.preventDefault(),
			form.method = 'POST',
			form.action = '/admin/coupons/' + event.target.parentNode.dataset.id + '/toggle_status',
			document.body.appendChild(form),
			form.submit()
		}, false)
	}),
	document.querySelector('#search')?.addEventListener('submit', event => {
		let url = event.target.action, replacement = {' ': '+', ':': '', '\/': ''};
		event.preventDefault(),
		event.target.keyword.value && (url += '/keyword:' + event.target.keyword.value.trim().replace(/ |:|\//g, match => {
			return replacement[match]
		})),
		event.target.status.value && (url += '/status:' + event.target.status.value),
		location.href = url
	}, false)
</script>
