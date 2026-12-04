{include file='header.html'}

<body>
<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="message.php?do=inbox">Pesan</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="main.php">
							<i class="fa-solid fa-house"></i>
						</a></li>
			<li class="breadcrumb-item"><a href="message.php?do=inbox">Inbox</a></li>
			<li class="breadcrumb-item active" aria-current="page">Detail Pesan</li>
		</ol>
	</nav>
</div>

						<div class="card">
<div class="card-header">
							<h2 class="card-title h6 mb-0">{$Detail.vSubject}</h2>
						</div>
<div class="card-body">

{$reportMessage}

<table class="table table-striped">
<tr>
<td><b>Dari:</b>&nbsp;{$Detail.vUsername}<br /><a href="message.php?do=add&id={$Detail.id}" title="Reply"><img src="assets/image/send-email-small.png" border="0" /></a></td>
</tr>
<tr>
<td><b>Kepada:</b><br />{$Detail.vTo}</td>
</tr>
<tr>
<td><b>Tanggal:</b><br />{$Detail.dTanggal|date_format:"%A, %d %B %Y - %H:%M:%S"}</td>
</tr>
<tr>
<td><b>Subject:</b><br />{$Detail.vSubject}</td>
</tr>
<tr>
<td><b>Pesan:</b><br />{$Detail.tMessage|replace:"\n":"<br />"}</td>
</tr>
</table>

</div>
</div>
