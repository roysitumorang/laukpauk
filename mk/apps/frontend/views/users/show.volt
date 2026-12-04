<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/users/{{ user.id }}">{{ user.name }}</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/users">Daftar Member</a></li>
			<li class="breadcrumb-item active" aria-current="page">{{ user.name }}</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">{{ user.name }}</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<div>
		{{ partial('partials/tabs_user', ['user': user, 'expand': 'show_user']) }}
		<div class="tab-content">
			<div id="show_user" class="tab-pane active">
				<div class="table-responsive">
					<table class="table table-striped align-middle">
						<thead>
							<tr>
								<th><b>Nama</b></td>
								<th><b>Login Terakhir</b></td>
								<th><b>Status</b></td>
							</tr>
						</thead>
						<tbody>
							<tr>
								<td>
									{{ user.name }}{% if user.company %} / {{ user.company }}{% endif %}
								</td>
								<td>
									<i class="fa-solid fa-right-to-bracket"></i>&nbsp;{{ lastLogin | default('No login yet') }}
								</td>
								<td>
									{{ status[user.status] }}
								</td>
							</tr>
						</tbody>
					</table>
				</div>
				<div class="table-responsive">
					<table class="table table-striped align-middle">
						<tr>
							<td rowspan="{% if user.email %}9{% else %}8{% endif %}" width="5%">
							{% if user.avatar %}
								<img src="/assets/image/{{ user.thumbnail }}"><br>
								<form method="POST" action="/users/{{ user.id }}/delete_avatar" onsubmit="if(!confirm('Anda yakin menghapus gambar ini ?'))return !1">
									<button type="submit"><i class="fa-regular fa-trash-can fa-2x"></i></button>
								</form>
							{% else %}
								<img src="/assets/image/no_picture_300.png">
							{% endif %}
							</td>
						</tr>
						<tr>
							<td>Tanggal Lahir</td>
							<td>{{ user.dateOfBirth | default('Belum ada data') }}</td>
						</tr>
						<tr>
							<td>Jenis Kelamin</td>
							<td>{{ user.gender | default('Belum ada data') }}</td>
						</tr>
						{% if user.role.name == 'Merchant' %}
						<tr>
							<td>Buka</td>
							<td>{{ user.businessDays() }} ({{ user.businessOpeningHour }}.00-{{ user.businessClosingHour }}.00 WIB)</td>
						</tr>
						<tr>
							<td>Pengantaran</td>
							<td>{{ user.deliveryHours() }}</td>
						</tr>
						{% endif %}
					</table>
				</div>
				<div class="table-responsive">
					<table class="table table-striped align-middle">
						<tr>
							<td>Alamat</td>
							<td>{{ user.address | default('-') }}, {{ user.village.name }}, {{ user.village.subdistrict.name }}, {{ user.village.subdistrict.city.name }}, {{ user.village.subdistrict.city.province.name }}</td>
						</tr>
						<tr>
							<td>Tanggal / IP Pendaftaran / Aktivasi </td>
							<td>{{ user.createdAt }} /{{ user.registrationIp }} / {{ user.activatedAt | default('Belum aktif') }}
						</tr>
						<tr>
							<td>Total Order / Pending / Completed / Cancelled</td>
							<td>{{ total.orders }} / {{ total.pending_orders }} / {{ total.completed_orders }} / {{ total.cancelled_orders }}</td>
						</tr>
						{% if user.role.name == 'Merchant' %}
						<tr>
							<td>Produk</td>
							<td>{{ totalProducts }}</td>
						</tr>
						<tr>
							<td>Service Area</td>
							<td>{{ totalCoverageAreas }}</td>
						</tr>
						{% endif %}
					</table>
				</div>
			</div>
		</div>
	</div>
	</div>
</div>
