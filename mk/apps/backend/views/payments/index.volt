<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/payments{% if page.current > 1%}/index/page:{{ page.current }}{% endif %}">Daftar Pembayaran Deposit</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Pembayaran Deposit</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Pembayaran Deposit</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<div style="padding:10px;background:#e5f2ff;font-size:14px;color:#333333">
		<strong>Total Pembayaran:</strong>&nbsp;{{ totalPayments }} /
		<small>
			<strong>Menunggu konfirmasi:</strong>&nbsp;{{ totalPendingPayments }} /
			<strong>Diterima:</strong>&nbsp;{{ totalApprovedPayments }} /
			<strong>Ditolak:</strong>&nbsp;{{ totalRejectedPayments }}
		</small>
	</div>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<tr>
				<td>
					<!-- Main Content //-->
					<form action="/admin/payments" method="GET" id="search">
						<b>Cari berdasarkan:</b>
						status
						<select class="form-select" name="status">
							<option value="">Semua Status</option>
							{% for value, label in allStatus %}
							<option value="{{ value }}"{% if currentStatus === value %} selected{% endif %}>{{ label }}</option>
							{% endfor %}
						</select>&nbsp;&nbsp;
						<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Merchant / Kode Pembayaran">&nbsp;
						<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> Cari</button>
					</form>
				</td>
			</tr>
		</table>
	</div>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th class="text-center" width="5%">No</th>
					<th class="text-center">Kode Pembayaran</th>
					<th class="text-center">Pembayar</th>
					<th class="text-center">Rekening Asal Pembayaran</th>
					<th class="text-center">Rekening Tujuan Pembayaran</th>
					<th class="text-center">Jumlah Pembayaran</th>
					<th class="text-center">Tanggal Jam</th>
					<th class="text-center">Status Pembayaran</th>
					<th class="text-center" colspan="2">#</th>
				</tr>
			</thead>
			<tbody>
			{% for payment in payments %}
				<tr id="{{ payment.id }}">
					<td class="text-end">{{ payment.rank }}</td>
					<td>#{{ payment.code }}</td>
					<td><a href="/admin/users/{{ payment.userId }}" target="_blank">{{ payment.user.company }}</a></td>
					<td>{{ payment.payerBank }} / {{ payment.payerAccountNumber }}</td>
					<td>{{ payment.bankAccount.bank }} / {{ payment.bankAccount.number }}</td>
					<td>Rp. {{ payment.amount | number_format }}</td>
					<td class="text-nowrap">{{ payment.createdAt }}</td>
					<td>
						{% if payment.status == 1 %}
							Diterima
						{% elseif payment.status == -1 %}
							Ditolak
						{% else %}
							Menunggu Konfirmasi
						{% endif %}
					</td>
					<td class="text-center">
						{% if payment.status == 0 %}
						<form method="POST" action="/admin/payments/{{ payment.id }}/approve">
							<input type="hidden" name="next" value="{{ next }}">
							<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i></button>
						</form>
						{% endif %}
					</td>
					<td class="text-center">
						{% if payment.status == 0 %}
						<form method="POST" action="/admin/payments/{{ payment.id }}/reject">
							<input type="hidden" name="next" value="{{ next }}">
							<button type="submit" class="btn btn-danger"><i class="fa-solid fa-xmark"></i></button>
						</form>
						{% endif %}
					</td>
				</tr>
			{% elsefor %}
				<tr>
					<td colspan="8"><i>Belum ada nomor rekening</i></td>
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
			<li class="page-item"><a class="page-link" href="/admin/payments{% if i > 1 %}/index/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
<script>
	let search = document.getElementById('search'), url = '/admin/payments/index', replacement = {' ': '+', ':': '', '\/': ''};
	search.addEventListener('submit', event => {
		event.preventDefault();
		if (search.status.value) {
			url += '/status:' + search.status.value;
		}
		if (search.keyword.value) {
			url += '/keyword:' + search.keyword.value.trim().replace(/ |:|\//g, match => {
				return replacement[match];
			});
		}
		location.href = url;
	}, false)
</script>
