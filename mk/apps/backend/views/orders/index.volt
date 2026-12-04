<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/orders/index{% if from %}/from:{{ from }}{% endif %}{% if to %}/to:{{ to }}{% endif %}{% if code %}/code:{{ code }}{% endif %}{% if currentStatus %}/status:{{ currentStatus }}{% endif %}{% if mobilePhone %}/mobile_phone:{{ mobilePhone }}{% endif %}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}">Order List</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/orders/index{% if from %}/from:{{ from }}{% endif %}{% if to %}/to:{{ to }}{% endif %}{% if code %}/code:{{ code }}{% endif %}{% if currentStatus %}/status:{{ currentStatus }}{% endif %}{% if mobilePhone %}/mobile_phone:{{ mobilePhone }}{% endif %}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}"">Order List</a></li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Order List</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	{{ tag.form(['action': '/admin/orders/index', 'method': 'GET', 'id': 'search']) }}
		<table class="table table-striped">
			<tr>
				<td>
					<i class="fa-solid fa-calendar-days"></i> Dari Tanggal :<br>
					{{ tag.inputDate('from', from, ['class': 'form-control form-30']) }}
				</td>
				<td>
					<i class="fa-solid fa-calendar-days"></i> Sampai Tanggal :<br>
					{{ tag.inputDate('to', to, ['class': 'form-control form-30']) }}
				</td>
				<td>
					<i class="fa-regular fa-id-badge"></i> Nomor Order :<br>
					{{ tag.inputText('code', code, ['class': 'form-control text-center', 'size': 6, 'placeholder': 'Nomor Order']) }}
				</td>
				<td>
					<i class="fa-solid fa-tag"></i> Status :<br>
					{{ tag.selectField('status', orderStatus, currentStatus, [], null, '- Semua -') }}
				</td>
				<td>
					<i class="fa-solid fa-mobile-screen-button"></i> HP Merchant :<br>
					{{ tag.inputText('mobile_phone', mobilePhone, ['class': 'form-control text-center', 'size': 6, 'placeholder': 'HP Merchant']) }}
				</td>
				<td>
					<br>
					<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> CARI</button>
				</td>
			</tr>
		</table>
	{{ tag.close('form') }}
	<table class="table table-striped">
		<tr>
			<td class="text-center"><b>Total Order : {{ pagination.totalItems }}</b></td>
			<td class="text-center"><b>Total Tagihan : Rp. {{ totalFinalBill | number_format }}</b></td>
			<td class="text-center"><b>Total Biaya Admin : Rp. {{ totalAdminFee | number_format }}</b></td>
		</tr>
	</table>
	<table class="table table-striped">
		<thead>
			<tr>
				<th class="text-center">No</th>
				<th class="text-center">No. / Tgl Order</th>
				<th class="text-center">Status / Pengantaran</th>
				<th class="text-center">Pembeli</th>
				<th class="text-center">Penjual</th>
				<th class="text-center">Total / Biaya Admin</th>
				<th class="text-center">#</th>
			</tr>
		</thead>
		<tbody>
		{% for order in orders %}
			<tr id="{{ order.code }}">
				<td class="text-end">{{ order.rank }}</td>
				<td class="text-nowrap" style="background:#{% if order.status == 0 %}FFCCCC{% elseif order.status == 1 %}CCFFCC{% elseif order.status == -1 %}FF0000;color:#FFFFFF{% endif %}">
					<strong>
						#{{ order.code }}<br>
						<i class="fa-solid fa-calendar-days"></i> {{ order.createdAt | datetime }}
					</strong>
				</td>
				<td class="text-nowrap">
					<strong>
						{% if order.status == 1 %}
							<i class="fa-solid fa-circle-check"></i> COMPLETED
						{% elseif order.status == -1 %}
							<i class="fa-solid fa-circle-xmark"></i> CANCELLED
						{% else %}
							<i class="fa-solid fa-paper-plane"></i> HOLD
						{% endif %}
					</strong>
					<br>
					<strong><i class="fa-regular fa-calendar"></i> </strong>
					{{ order.scheduledDelivery | datetime }}
					<br>
					<strong><i class="fa-regular fa-calendar-check"></i> </strong>
					{% if order.status == 1 %}{{ order.actualDelivery | datetime }}{% else %}-{% endif %}
				</td>
				<td>
					<i class="fa-solid fa-user"></i> {{ order.name }}<br>
					<i class="fa-solid fa-mobile-screen-button"></i>&nbsp;{{ order.buyerPhone }}
				</td>
				<td>
					<i class="fa-solid fa-user"></i> {% if order.merchantCompany %}{{ order.merchantCompany }}{% else %}{{ order.merchantName }}{% endif %}<br>
					<i class="fa-solid fa-mobile-screen-button"></i>&nbsp;{{ order.merchantPhone }}
				</td>
				<td>
					<i class="fa-solid fa-bag-shopping"></i> Rp. {{ order.finalBill | number_format }}
					<br>
					<i class="fa-solid fa-square-check"></i> {% if order.adminFee %}Rp. {{ order.adminFee | number_format }}{% else %}-{% endif %}
				</td>
				<td>
					<a href="/admin/orders/{{ order.code }}" title="Detail"><i class="fa-solid fa-arrow-up-right-from-square fa-2x"></i></a>
				</td>
			</tr>
		{% elsefor %}
			<tr>
				<td colspan="7"><i>Belum ada order</i></td>
			</tr>
		{% endfor %}
		</tbody>
	</table>
	{% if pagination.last > 1 %}
	<div class="weepaging">
		<p>
			<b>Halaman:</b>&nbsp;&nbsp;
			{% for i in pages %}
				{% if i == pagination.current %}
					<b>{{ i }}</b>
				{% else %}
					<a href="/admin/orders/index{% if from %}/from:{{ from }}{% endif %}{% if to %}/to:{{ to }}{% endif %}{% if code %}/code:{{ code }}{% endif %}{% if currentStatus %}/status:{{ currentStatus }}{% endif %}{% if mobilePhone %}/mobile_phone:{{ mobilePhone }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a>
				{% endif %}
			{% endfor %}
		</p>
	</div>
	{% endif %}
	</div>
</div>
<script>
	document.querySelector('#search').addEventListener('submit', event => {
		let url = event.target.action, replacement = {' ': '+', ':': '', '\/': ''};
		event.preventDefault(),
		['from', 'to', 'code', 'status', 'mobile_phone'].forEach(function(attribute) {
			event.target[attribute].value && (url += '/' + attribute + ':' + event.target[attribute].value.trim().replace(/ |:|\//g, match => {
				return replacement[match]
			}));
		}),
		location.href = url
	}, false)
</script>
