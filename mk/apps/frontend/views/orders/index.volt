<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/orders/index{% if from %}/from:{{ from }}{% endif %}{% if to %}/to:{{ to }}{% endif %}{% if code %}/code:{{ code }}{% endif %}{% if currentStatus %}/status:{{ currentStatus }}{% endif %}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">Order List</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/orders/index{% if from %}/from:{{ from }}{% endif %}{% if to %}/to:{{ to }}{% endif %}{% if code %}/code:{{ code }}{% endif %}{% if currentStatus %}/status:{{ currentStatus }}{% endif %}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}"">Order List</a></li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Order List</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<form method="GET" action="/orders" id="search">
		<table class="table table-striped">
			<tr>
				<td>
					Dari Tanggal :<br>
					<input type="date" name="from" value="{{ from }}" class="form-control form-30">
				</td>
				<td>
					Sampai Tanggal :<br>
					<input type="date" name="to" value="{{ to }}" class="form-control form-30">
				</td>
				<td>
					Nomor Order :<br>
					<input type="text" name="code" value="{{ code }}" class="form-control text-center" size="6" placeholder="Nomor Order">
				</td>
				<td>
					Status Order :<br>
					<select name="status" class="form-control">
						<option value="">Any Status</option>
						{% for value, label in status %}
						<option value="{{ value }}"{% if currentStatus === value %} selected{% endif %}>{{ label }}</option>
						{% endfor %}
					</select>
				</td>
				<td>
					<br>
					<button type="submit" class="btn btn-info">CARI</button>
				</td>
			</tr>
		</table>
	</form>
	<table class="table table-striped">
		<tr>
			<td class="text-center"><b>Total Order : {{ page.totalItems }}</b></td>
			<td class="text-center"><b>Total Tagihan : Rp. {{ number_format(totalFinalBill) }}</b></td>
			<td class="text-center"><b>Total Biaya Admin : Rp. {{ number_format(totalAdminFee) }}</b></td>
		</tr>
	</table>
	<table class="table table-striped">
		<thead>
			<tr>
				<th class="text-center">No</th>
				<th class="text-center">No. / Tgl Order</th>
				<th class="text-center">Status / Pengantaran</th>
				<th class="text-center">Pembeli</th>
				<th class="text-center">Tagihan / Biaya Admin</th>
				<th class="text-center">#</th>
			</tr>
		</thead>
		<tbody>
		{% for order in orders %}
			<tr id="{{ order.id }}">
				<td class="text-end">{{ order.rank }}</td>
				<td class="text-nowrap" style="background:#{% if order.status == 0 %}FFCCCC{% elseif order.status == 1 %}CCFFCC{% elseif order.status == -1 %}FF0000;color:#FFFFFF{% endif %}">
					<strong>
						#{{ order.code }}<br>
						{{ date('Y-m-d H:i', strtotime(order.createdAt)) }}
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
					<strong>Jadwal :</strong>
					{{ date('Y-m-d H:i', strtotime(order.scheduledDelivery)) }}<br>
					<strong>Aktual :</strong>
					{% if order.status == 1 %}{{ date('Y-m-d H:i', strtotime(order.actualDelivery)) }}{% else %}-{% endif %}
				</td>
				<td>
					{{ order.name }}<br>
					<i class="fa-solid fa-square-phone"></i>&nbsp;{{ order.mobilePhone }}
				</td>
				<td class="text-end">
					Rp. {{ number_format(order.finalBill) }} / Rp. {{ number_format(order.adminFee) }}
				</td>
				<td>
					<a href="/orders/{{ order.id }}" title="Detail"><i class="fa-solid fa-circle-info fa-2x"></i></a>
				</td>
			</tr>
		{% elsefor %}
			<tr>
				<td colspan="6"><i>Belum ada order</i></td>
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
				<a href="/orders/index{% if from %}/from:{{ from }}{% endif %}{% if to %}/to:{{ to }}{% endif %}{% if code %}/code:{{ code }}{% endif %}{% if currentStatus %}/status:{{ currentStatus }}{% endif %}/page:{{ i }}">{{ i }}</a>
				{% endif %}
			{% endfor %}
		</p>
	</div>
	{% endif %}
	</div>
</div>
<script>
	let search = document.getElementById('search'), url = '/orders/index', replacement = {' ': '+', ':': '', '\/': ''};
	search.addEventListener('submit', event => {
		event.preventDefault();
		['from', 'to', 'code', 'status'].forEach(function(attribute) {
			if (search[attribute].value) {
				url += '/' + attribute + ':' + search[attribute].value.trim().replace(/ |:|\//g, match => {
					return replacement[match];
				});
			}
			location.href = url;
		}, false);
	});
</script>
